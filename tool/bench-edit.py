#!/usr/bin/env python3
"""Time unchanged repeats of dartgo and one-line comment edits, in milliseconds.

usage: tool/bench-edit.py <label> <package dir> <name>=<path of dartgo binary>...
Appends JSON lines to $RESULTS (default edit.jsonl). The numbers for unchanged projects and
edits in docs/benchmarks.md come from this script. It edits the first and the largest file
in lib/ and puts them back at the end. Needs flutter and pkill on PATH. The analyze worker is off for
unchanged repeats and on for edits; afterwards every worker of that binary is stopped.
"""
import json, os, pathlib, pty, re, signal, subprocess, sys, tempfile, threading, time

if len(sys.argv) < 4 or not all("=" in a for a in sys.argv[3:]):
    sys.exit(__doc__.strip())
label, package = sys.argv[1], pathlib.Path(sys.argv[2]).resolve()
tools = [a.split("=", 1) for a in sys.argv[3:]]
results = open(os.environ.get("RESULTS", "edit.jsonl"), "a")


def run(cmd, env, terminal=False):
    def timed(out):
        start = time.perf_counter()
        code = subprocess.run(cmd, cwd=package, env=env, stdin=subprocess.DEVNULL, stdout=out, stderr=out).returncode
        return round((time.perf_counter() - start) * 1000, 2), code

    if not terminal:
        with tempfile.TemporaryFile() as out:
            return timed(out)
    reader, writer = pty.openpty()

    def drain():
        try:
            while os.read(reader, 65536):
                pass
        except OSError:  # the last writer closed the terminal
            pass

    thread = threading.Thread(target=drain)
    thread.start()
    result = timed(writer)
    os.close(writer)
    thread.join()
    os.close(reader)
    return result


def measure(tool, what, cmd, env, warmups, runs, before, terminal=False, **extra):
    for i in range(-warmups, runs):
        before()
        ms, code = run(cmd, env, terminal)
        if i >= 0:
            row = {"project": label, "tool": tool, "what": what, "run": i, "ms": ms, "exit": code}
            results.write(json.dumps(row | extra) + "\n")


files = sorted((package / "lib").rglob("*.dart"))
targets = {"first file": files[0], "largest file": max(files, key=lambda f: f.stat().st_size)}
saved = {f: (f.read_bytes(), f.stat()) for f in targets.values()}
edits = 0


def restore():
    for f, (content, stat) in saved.items():
        f.write_bytes(content)
        os.utime(f, ns=(stat.st_atime_ns, stat.st_mtime_ns))


def measure_edits(tool, cmd, env, warmups, runs):
    for name, f in targets.items():
        content = saved[f][0]

        def edit():
            global edits
            edits += 1
            f.write_bytes(content + b"\n// edit %d\n" % edits)
            time.sleep(0.1)

        extra = {"file": f.relative_to(package).as_posix(), "lines": content.count(b"\n")}
        measure(tool, f"analyze after edit, {name}", cmd, env, warmups, runs, edit, **extra)
        restore()


signal.signal(signal.SIGTERM, lambda *_: sys.exit(143))  # so that finally puts the files back
try:
    for name, binary in tools:
        binary = str(pathlib.Path(binary).resolve())
        with tempfile.TemporaryDirectory() as cache:
            env = dict(os.environ, XDG_CACHE_HOME=cache)
            for var in ("DARTGO_NO_DAEMON", "DARTGO_NO_CACHE", "DARTGO_FORMAT_CACHE"):
                env.pop(var, None)
            alone, pause = dict(env, DARTGO_NO_DAEMON="1"), lambda: time.sleep(0.05)
            measure(name, "format unchanged", [binary, "format", "--output=none", "--set-exit-if-changed", "."], alone, 3, 20, pause)
            measure(name, "analyze unchanged", [binary, "analyze", "--no-pub"], alone, 3, 20, pause)
            measure(name, "analyze unchanged, terminal", [binary, "analyze", "--no-pub"], alone, 3, 20, pause, terminal=True)
            try:
                measure_edits(name, [binary, "analyze", "--no-pub"], env, 3, 10)
            finally:
                subprocess.run(["pkill", "-f", re.escape(binary) + " _analyze-daemon"])
                time.sleep(1)
    measure_edits("flutter", ["flutter", "analyze", "--no-pub"], os.environ, 2, 5)
finally:
    restore()
