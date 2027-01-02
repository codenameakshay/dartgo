package testrunner

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/codenameakshay/dartgo/internal/proc"
	"github.com/codenameakshay/dartgo/internal/project"
)

var residentWorkSeq atomic.Uint64

// uniqueWorkDill allocates a private per-invocation dill path inside dir so
// concurrent dartgo test runs in the same checkout never share a
// frontend_server --output-dill path. The returned cleanup removes the work
// dill and any frontend_server sidecar files after the compiler closes.
func uniqueWorkDill(dir, prefix string) (string, func()) {
	_ = os.MkdirAll(dir, 0o755)
	var path string
	if f, err := os.CreateTemp(dir, prefix+"-*.dill"); err == nil {
		path = f.Name()
		_ = f.Close()
	} else {
		path = filepath.Join(dir, fmt.Sprintf("%s-%d-%d.dill", prefix, os.Getpid(), residentWorkSeq.Add(1)))
	}
	cleanup := func() {
		_ = os.Remove(path)
		_ = os.Remove(path + ".incremental.dill")
		_ = os.Remove(path + ".seed.dill")
	}
	return path, cleanup
}

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func (b *lockedBuffer) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf.Reset()
}

// residentCompiler manages a single persistent frontend_server process across
// multiple chunk compilations (and compile-error isolation splits), keeping
// package:flutter, package:flutter_test, and project libraries hot in RAM.
type residentCompiler struct {
	env                 Env
	dir                 string
	packages            string
	workDill            string
	defines             []string
	trackWidgetCreation bool

	cmd          *exec.Cmd
	stdin        io.WriteCloser
	stdout       *bufio.Reader
	stderr       lockedBuffer
	waitCh       chan error
	started      bool
	usedInitFrom bool
	startedAt    time.Time // when the running (or last) process started
	lastGoodDill string
	sources      map[string]struct{}
	seq          int
}

func newResidentCompiler(env Env, dir, packages, workDill string, defines []string, trackWidgetCreation bool) *residentCompiler {
	return &residentCompiler{
		env:                 env,
		dir:                 dir,
		packages:            packages,
		workDill:            workDill,
		defines:             defines,
		trackWidgetCreation: trackWidgetCreation,
		sources:             make(map[string]struct{}),
	}
}

func (c *residentCompiler) start(initFrom string) error {
	c.kill()
	_ = os.Remove(c.workDill)
	_ = os.Remove(c.workDill + ".incremental.dill")
	args := c.env.frontendArgsFor(c.packages, c.workDill, initFrom, c.defines, c.trackWidgetCreation)
	cmd := exec.Command(c.env.DartAOT, args...)
	proc.NewGroup(cmd)
	cmd.Dir = c.dir
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return err
	}
	c.stderr.Reset()
	cmd.Stderr = &c.stderr
	c.startedAt = time.Now()
	if err := cmd.Start(); err != nil {
		return err
	}
	c.cmd = cmd
	c.stdin = stdin
	c.stdout = bufio.NewReaderSize(stdout, 1<<20)
	c.waitCh = make(chan error, 1)
	go func() { c.waitCh <- cmd.Wait() }()
	c.started = false
	c.usedInitFrom = initFrom != ""
	c.sources = make(map[string]struct{})
	return nil
}

// isDartDiagnosticError reports whether err is a CompileError carrying real
// Dart frontend diagnostics (syntax/type errors) rather than a compiler crash
// or empty failure.
func isDartDiagnosticError(err error) bool {
	var ce *CompileError
	if !errors.As(err, &ce) {
		return false
	}
	return strings.Contains(ce.Diagnostics, "Error:")
}

// compile compiles scriptPath and places the resulting standalone dill at
// outDill (if non-empty). When initFrom is non-empty and the resident has not
// yet started, it seeds the resident from initFrom and retries once cold if
// that initial warm compile crashes or fails without Dart diagnostics.
func (c *residentCompiler) compile(ctx context.Context, scriptPath, outDill, initFrom string) ([]string, error) {
	if outDill != "" {
		if err := os.Remove(outDill); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("remove stale compile output %s: %w", outDill, err)
		}
	}
	wasRunning := c.cmd != nil
	freshWithSeed := !wasRunning && initFrom != ""
	deps, crashed, err := c.compileOnce(ctx, scriptPath, outDill, initFrom, nil)
	shouldRetry := (wasRunning && crashed) || (freshWithSeed && (crashed || !isDartDiagnosticError(err)))
	if err != nil && ctx.Err() == nil && shouldRetry {
		c.kill()
		if outDill != "" {
			if removeErr := os.Remove(outDill); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
				return nil, fmt.Errorf("remove failed warm compile output %s: %w", outDill, removeErr)
			}
		}
		retryInit := ""
		if !freshWithSeed {
			retryInit = c.lastGoodDill
		}
		deps, crashed, err = c.compileOnce(ctx, scriptPath, outDill, retryInit, nil)
	}
	var ce *CompileError
	if crashed && errors.As(err, &ce) {
		ce.Crashed = true
	}
	if err == nil && outDill != "" {
		c.lastGoodDill = outDill
	}
	return deps, err
}

// recompileInvalidating sends an incremental recompile to an already-started
// resident compiler, invalidating the explicit list of file:// URIs instead of
// only scriptPath. Because the previous compile sent "accept\nreset\n", the
// frontend writes a complete standalone dill to outDill.
func (c *residentCompiler) recompileInvalidating(ctx context.Context, scriptPath, outDill string, invalidatedURIs []string) ([]string, error) {
	if c.cmd == nil || !c.started {
		return nil, errors.New("resident compiler is not started")
	}
	if outDill != "" {
		if err := os.Remove(outDill); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("remove stale compile output %s: %w", outDill, err)
		}
	}
	deps, crashed, err := c.compileOnce(ctx, scriptPath, outDill, "", invalidatedURIs)
	var ce *CompileError
	if crashed && errors.As(err, &ce) {
		ce.Crashed = true
	}
	return deps, err
}

func (c *residentCompiler) compileOnce(ctx context.Context, scriptPath, outDill, initFrom string, invalidatedURIs []string) ([]string, bool, error) {
	if ctx.Err() != nil {
		return nil, false, fmt.Errorf("compile of %s canceled: %w", scriptPath, ctx.Err())
	}
	if c.cmd == nil {
		if err := c.start(initFrom); err != nil {
			return nil, false, err
		}
	}

	cmd := c.cmd
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			killProcessGroup(cmd)
		case <-done:
		}
	}()

	uri := project.FileURL(scriptPath).String()
	var writeErr error
	if !c.started {
		c.started = true
		_, writeErr = io.WriteString(c.stdin, "compile "+uri+"\n")
	} else {
		c.seq++
		key := fmt.Sprintf("dartgo-k-%d", c.seq)
		var req strings.Builder
		req.WriteString("recompile ")
		req.WriteString(uri)
		req.WriteByte(' ')
		req.WriteString(key)
		req.WriteByte('\n')
		if len(invalidatedURIs) > 0 {
			for _, u := range invalidatedURIs {
				req.WriteString(u)
				req.WriteByte('\n')
			}
		} else {
			req.WriteString(uri)
			req.WriteByte('\n')
		}
		req.WriteString(key)
		req.WriteByte('\n')
		_, writeErr = io.WriteString(c.stdin, req.String())
	}
	if writeErr != nil {
		c.kill()
		if ctx.Err() != nil {
			return nil, false, fmt.Errorf("compile of %s canceled: %w", scriptPath, ctx.Err())
		}
		return nil, true, &CompileError{Script: scriptPath, Diagnostics: writeErr.Error()}
	}

	diag, actualDill, errCount, framed := c.readCompileResponse()
	if ctx.Err() != nil {
		c.kill()
		return nil, false, fmt.Errorf("compile of %s canceled: %w", scriptPath, ctx.Err())
	}
	if !framed {
		stderrText := strings.TrimSpace(c.stderr.String())
		c.kill()
		msg := diag
		if stderrText != "" {
			if msg != "" {
				msg += "\n"
			}
			msg += stderrText
		}
		return nil, true, &CompileError{Script: scriptPath, Diagnostics: msg}
	}
	if errCount > 0 {
		// Shut down after a compile error (mirroring flutter_tools' TestCompiler)
		// so a subsequent compile never hits IncrementalSerializer crashes; the
		// next compile restarts cleanly seeded from lastGoodDill if available.
		c.kill()
		return nil, false, &CompileError{Script: scriptPath, Diagnostics: diag}
	}
	st, err := os.Stat(actualDill)
	if err != nil || !st.Mode().IsRegular() || st.Size() == 0 {
		c.kill()
		return nil, true, &CompileError{Script: scriptPath, Diagnostics: fmt.Sprintf("frontend produced no usable dill at %s\n%s", actualDill, diag)}
	}
	if outDill != "" {
		if err := moveDillCtx(ctx, actualDill, outDill); err != nil {
			_ = os.Remove(actualDill)
			c.kill()
			return nil, false, err
		}
	} else if c.lastGoodDill == "" {
		seed := c.workDill + ".seed.dill"
		if err := moveDillCtx(ctx, actualDill, seed); err == nil {
			c.lastGoodDill = seed
		} else {
			_ = os.Remove(actualDill)
		}
	} else {
		_ = os.Remove(actualDill)
	}
	if _, err := io.WriteString(c.stdin, "accept\nreset\n"); err != nil {
		c.kill()
	}
	deps := make([]string, 0, len(c.sources))
	for u := range c.sources {
		deps = append(deps, u)
	}
	sort.Strings(deps)
	return deps, false, nil
}

func moveDillCtx(ctx context.Context, src, dst string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if sameFilePath(src, dst) {
		return nil
	}
	if err := os.Remove(dst); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	if err := copyFileAtomicCtx(ctx, src, dst); err != nil {
		return err
	}
	_ = os.Remove(src)
	return nil
}

func (c *residentCompiler) readCompileResponse() (diag, actualDill string, errCount int, ok bool) {
	key := ""
	inDeps := false
	var body []string
	var rawLines []string
	for {
		line, err := c.stdout.ReadString('\n')
		if len(line) > 0 {
			l := strings.TrimRight(line, "\r\n")
			rawLines = append(rawLines, l)
			switch {
			case key == "" && strings.HasPrefix(l, "result "):
				key = strings.TrimSpace(strings.TrimPrefix(l, "result "))
				if key == "" {
					return strings.TrimSpace(strings.Join(rawLines, "\n")), "", 0, false
				}
			case key != "" && l == key:
				if !inDeps {
					inDeps = true
				}
			case key != "" && strings.HasPrefix(l, key+" "):
				rest := strings.TrimSpace(strings.TrimPrefix(l, key))
				cut := strings.LastIndexFunc(rest, unicode.IsSpace)
				if cut > 0 {
					pathText := strings.TrimSpace(rest[:cut])
					countText := strings.TrimSpace(rest[cut:])
					n, parseErr := strconv.Atoi(countText)
					if parseErr != nil || n < 0 {
						return strings.TrimSpace(strings.Join(rawLines, "\n")), "", 0, false
					}
					return strings.TrimSpace(strings.Join(body, "\n")), pathText, n, true
				}
				if !inDeps {
					body = append(body, l)
				}
			case key != "" && inDeps:
				if strings.HasPrefix(l, "+") {
					c.sources[l[1:]] = struct{}{}
				} else if strings.HasPrefix(l, "-") {
					delete(c.sources, l[1:])
				}
			case key != "":
				body = append(body, l)
			}
		}
		if err != nil {
			return strings.TrimSpace(strings.Join(rawLines, "\n")), "", 0, false
		}
	}
}

func (c *residentCompiler) kill() {
	if c.cmd == nil {
		return
	}
	if c.stdin != nil {
		_ = c.stdin.Close()
		c.stdin = nil
	}
	killProcessGroup(c.cmd)
	if c.waitCh != nil {
		select {
		case <-c.waitCh:
		case <-time.After(500 * time.Millisecond):
		}
		c.waitCh = nil
	}
	c.cmd = nil
	c.stdout = nil
	c.started = false
}

func (c *residentCompiler) close() {
	if c.cmd == nil {
		return
	}
	if c.stdin != nil {
		_, _ = io.WriteString(c.stdin, "quit\n")
		_ = c.stdin.Close()
		c.stdin = nil
	}
	if c.waitCh != nil {
		select {
		case <-c.waitCh:
		case <-time.After(300 * time.Millisecond):
			killProcessGroup(c.cmd)
			<-c.waitCh
		}
		c.waitCh = nil
	}
	killProcessGroup(c.cmd)
	c.cmd = nil
	c.stdout = nil
	c.started = false
}
