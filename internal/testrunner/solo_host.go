package testrunner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type soloChild struct {
	cmd      *exec.Cmd
	waitCh   chan struct{}
	mu       sync.Mutex
	stopped  bool
	exitCode int
	released bool
}

type soloControlServer struct {
	runner     *runner
	ctx        context.Context
	pathToDill map[string]string
	sem        chan struct{}
	srv        *http.Server
	baseURL    string
	observed   string // folder with the observers' records

	mu       sync.Mutex
	children map[string]*soloChild
	closed   bool
	startWG  sync.WaitGroup
	// waiting counts /start requests queued for a tester slot. The host is
	// silent meanwhile, which is not the same as idle.
	waiting atomic.Int32
}

func newSoloControlServer(ctx context.Context, r *runner, pathToDill map[string]string, sem chan struct{}) (*soloControlServer, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	sc := &soloControlServer{
		runner:     r,
		ctx:        ctx,
		pathToDill: pathToDill,
		sem:        sem,
		baseURL:    "http://" + ln.Addr().String(),
		observed:   r.newObserveDir(),
		children:   make(map[string]*soloChild),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/start", sc.handleStart)
	mux.HandleFunc("/stop", sc.handleStop)
	mux.HandleFunc("/wait", sc.handleWait)
	sc.srv = &http.Server{Handler: mux}
	go func() {
		_ = sc.srv.Serve(ln)
	}()
	return sc, nil
}

func (sc *soloControlServer) close() {
	sc.mu.Lock()
	sc.closed = true
	children := make([]*soloChild, 0, len(sc.children))
	for tok, ch := range sc.children {
		children = append(children, ch)
		delete(sc.children, tok)
	}
	sc.mu.Unlock()

	for _, ch := range children {
		ch.mu.Lock()
		ch.stopped = true
		ch.mu.Unlock()
		killProcessGroup(ch.cmd)
	}
	for _, ch := range children {
		<-ch.waitCh
	}
	sc.startWG.Wait()
	_ = sc.srv.Close()
}

func (sc *soloControlServer) acquireSem(ctx context.Context) bool {
	if sc.sem == nil {
		return true
	}
	select {
	case sc.sem <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	case <-sc.ctx.Done():
		return false
	}
}

func (sc *soloControlServer) releaseSem(ch *soloChild) {
	if sc.sem == nil {
		return
	}
	ch.mu.Lock()
	if ch.released {
		ch.mu.Unlock()
		return
	}
	ch.released = true
	ch.mu.Unlock()
	<-sc.sem
}

func (sc *soloControlServer) handleStart(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Token string `json:"token"`
		Path  string `json:"path"`
		WSURL string `json:"wsUrl"`
	}
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	dill, ok := sc.pathToDill[body.Path]
	if !ok || dill == "" {
		http.Error(w, "unknown test path: "+body.Path, http.StatusBadRequest)
		return
	}
	sc.waiting.Add(1)
	acquired := sc.acquireSem(req.Context())
	sc.waiting.Add(-1)
	if !acquired {
		http.Error(w, "canceled", http.StatusServiceUnavailable)
		return
	}

	sc.mu.Lock()
	if sc.closed || sc.ctx.Err() != nil {
		sc.mu.Unlock()
		if sc.sem != nil {
			<-sc.sem
		}
		http.Error(w, "shutting down", http.StatusServiceUnavailable)
		return
	}
	sc.startWG.Add(1)
	sc.mu.Unlock()
	defer sc.startWG.Done()

	r := sc.runner
	r.mu.Lock()
	r.report.Testers++
	testerNum := r.report.Testers
	r.mu.Unlock()

	logPath := filepath.Join(r.dir, fmt.Sprintf("solo-%s-%d.log", body.Token, testerNum))
	logf, err := os.Create(logPath)
	if err != nil {
		if sc.sem != nil {
			<-sc.sem
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	cmdArgs := []string{
		"--disable-vm-service",
		"--enable-checked-mode",
		"--verify-entry-points",
		"--enable-software-rendering",
		"--skia-deterministic-rendering",
		"--non-interactive",
		"--use-test-fonts",
		"--disable-asset-fonts",
		"--packages=" + r.pc,
	}
	if r.assets != "" {
		cmdArgs = append(cmdArgs, "--flutter-assets-dir="+r.assets)
	}
	if r.env.ICUData != "" {
		cmdArgs = append([]string{"--icu-data-file-path=" + r.env.ICUData}, cmdArgs...)
	}
	cmdArgs = append(cmdArgs, dill)

	cmd := exec.Command(r.env.Tester, cmdArgs...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Dir = r.opts.Root
	cmd.Stdout, cmd.Stderr = logf, logf
	flutterTest := "true"
	if v, ok := os.LookupEnv("FLUTTER_TEST"); ok {
		flutterTest = v
	}
	cmd.Env = append(r.env.testerEnviron(),
		"FLUTTER_TEST="+flutterTest,
		"FONTCONFIG_FILE="+filepath.Join(r.dir, "fonts", "fonts.conf"),
		"APP_NAME="+r.opts.AppName,
		"DARTGO_SOLO_PATH="+body.Path,
		"DARTGO_WS_URL="+body.WSURL,
	)
	if r.assets != "" {
		cmd.Env = append(cmd.Env, "UNIT_TEST_ASSETS="+r.assets)
	}
	if sc.observed != "" {
		cmd.Env = append(cmd.Env, observeDirEnv+"="+sc.observed)
	}
	if err := startWatched(cmd); err != nil {
		_ = logf.Close()
		if sc.sem != nil {
			<-sc.sem
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	began := time.Now()
	ch := &soloChild{
		cmd:    cmd,
		waitCh: make(chan struct{}),
	}
	sc.mu.Lock()
	if sc.closed {
		sc.mu.Unlock()
		ch.mu.Lock()
		ch.stopped = true
		ch.mu.Unlock()
		killProcessGroup(cmd)
		_ = waitWatched(cmd)
		_ = logf.Close()
		if sc.sem != nil {
			<-sc.sem
		}
		http.Error(w, "shutting down", http.StatusServiceUnavailable)
		return
	}
	sc.children[body.Token] = ch
	sc.mu.Unlock()

	go func() {
		defer close(ch.waitCh)
		defer logf.Close()
		waitErr := waitWatched(cmd)
		killProcessGroup(cmd)
		ch.mu.Lock()
		ch.exitCode = processExitCode(waitErr)
		ch.mu.Unlock()
		sc.releaseSem(ch)
		if r.opts.Verbose {
			r.writeErr("solo tester %d: 1 file, started +%.1fs, ran %.1fs\n", testerNum,
				began.Sub(r.start).Seconds(), time.Since(began).Seconds())
		}
	}()

	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"ok":true}`))
}

func (sc *soloControlServer) handleStop(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	sc.mu.Lock()
	ch := sc.children[body.Token]
	sc.mu.Unlock()
	if ch != nil {
		ch.mu.Lock()
		ch.stopped = true
		ch.mu.Unlock()
		killProcessGroup(ch.cmd)
		<-ch.waitCh
		sc.mu.Lock()
		delete(sc.children, body.Token)
		sc.mu.Unlock()
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"ok":true}`))
}

func (sc *soloControlServer) handleWait(w http.ResponseWriter, req *http.Request) {
	token := req.URL.Query().Get("token")
	sc.mu.Lock()
	ch := sc.children[token]
	sc.mu.Unlock()
	if ch == nil {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"exitCode":0,"stopped":true}`))
		return
	}
	select {
	case <-ch.waitCh:
	case <-req.Context().Done():
		return
	case <-sc.ctx.Done():
		return
	}
	ch.mu.Lock()
	resp := map[string]any{
		"exitCode": ch.exitCode,
		"stopped":  ch.stopped,
	}
	ch.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// runSoloGroup runs a slice of solo test files (each in its own lightweight
// direct-boot flutter_tester process running child{k}.dill without root.dill)
// coordinated by a single host-side package:test_core process over localhost
// WebSockets.
func (r *runner) runSoloGroup(ctx context.Context, files []string, pathToDill map[string]string, sem chan struct{}, allowRerun bool) {
	if len(files) == 0 || ctx.Err() != nil {
		return
	}
	r.mu.Lock()
	r.seq++
	id := r.seq
	st := NewShardState()
	r.states = append(r.states, st)
	r.mu.Unlock()

	ctrl, err := newSoloControlServer(ctx, r, pathToDill, sem)
	if err != nil {
		r.mu.Lock()
		r.report.Crashed++
		r.mu.Unlock()
		r.addResults([]TestResult{{
			File: files[0], Name: "(tester crashed)", Result: "error", synthetic: true,
			Errors: []TestError{{Message: "start solo control server: " + err.Error()}},
		}})
		return
	}
	defer ctrl.close()

	out := r.executeSoloHost(ctx, id, files, ctrl, st)
	ctrl.close()
	if ctx.Err() != nil && !r.stopped.Load() {
		return
	}
	if (out.exitCode == 64 || out.exitCode == 65 || out.exitCode == 66) && !st.SawAnySuite() {
		r.mu.Lock()
		r.setupError = "package:test rejected the test arguments or configuration"
		r.mu.Unlock()
		return
	}

	done := st.CompleteFiles()
	r.mu.Lock()
	for p, d := range done {
		r.timing[p] = d
	}
	r.mu.Unlock()

	selected := pathSet(files)
	visible, failedResult := false, false
	var unexpectedFailures []TestResult
	for _, result := range st.Results(nil) {
		visible = visible || !result.Hidden
		if result.Failed() {
			failedResult = true
			if _, ok := selected[result.File]; !ok {
				unexpectedFailures = append(unexpectedFailures, result)
			}
		}
	}
	r.addResults(unexpectedFailures)
	validNoTestsExit := out.exitCode == 79 && st.SuccessfulTerminal() && !visible
	terminalFailure := st.Finished() && !st.SuccessfulTerminal()
	normalFailureExit := terminalFailure && out.exitCode == 1 && failedResult
	if validNoTestsExit {
		logBytes, _ := os.ReadFile(out.logPath)
		for _, prefix := range []string{"No tests were found.", "No tests match "} {
			if idx := strings.Index(string(logBytes), prefix); idx != -1 {
				r.mu.Lock()
				r.noTestsNote = strings.TrimSpace(string(logBytes[idx:]))
				r.mu.Unlock()
				break
			}
		}
	}

	var missing []string
	normalExit := !out.timedOut && (normalFailureExit || validNoTestsExit || st.SuccessfulTerminal() && out.exitCode == 0)
	completed := map[string]float64{}
	for _, f := range files {
		if d, ok := done[f]; ok {
			completed[f] = d
		} else if normalExit && !st.SawSuite(f) {
			completed[f] = 0
		} else {
			missing = append(missing, f)
		}
	}
	if r.opts.FailFast && (failedResult || r.stopped.Load()) {
		r.stopRun()
		r.addResults(st.Results(completed))
		r.addResults(st.observedResults(pathSet(missing), false))
		return
	}
	conflicting := st.conflictingEvents()
	crashed := conflicting || !st.Finished() || (st.SuccessfulTerminal() && out.exitErr != nil && !validNoTestsExit) || (terminalFailure && !normalFailureExit)
	if !crashed && len(missing) == 0 {
		r.addResults(st.Results(completed))
		if allowRerun { // after a crash the run fails, and must fail again
			r.storePassingSuites(st, out.recorder, completed, ctrl.observed)
		}
		return
	}

	reason := fmt.Sprintf("solo host %d exited without finishing", id)
	if out.timedOut {
		reason = fmt.Sprintf("solo host %d produced no events for %s and was killed", id, r.opts.IdleTimeout)
	} else if conflicting {
		reason = fmt.Sprintf("solo host %d produced conflicting test events", id)
	}
	r.mu.Lock()
	r.report.Crashed++
	var processExit *exec.ExitError
	if !out.timedOut && !conflicting && !st.Finished() && st.SawAnySuite() && errors.As(out.exitErr, &processExit) {
		r.report.unexpectedExits++
	}
	r.mu.Unlock()
	r.addResults(st.Results(completed))
	if len(missing) == 0 {
		r.note(Rerun{Reason: reason + " (all files had finished)"})
		return
	}
	if !allowRerun {
		r.addResults(st.Results(pathSet(missing)))
		r.addResults([]TestResult{{File: missing[0], Name: "(tester crashed)", Result: "error",
			synthetic: true, Errors: []TestError{{Message: reason + exitNote(out.exitErr) + "\n" + tailFile(out.logPath, 30)}}}})
		return
	}
	r.addResults(st.ObservedFailures(pathSet(missing)))
	r.note(Rerun{Reason: reason, Files: missing})
	for _, f := range missing {
		if ctx.Err() != nil {
			return
		}
		if r.isRootless(f) {
			r.runSoloGroup(ctx, []string{f}, pathToDill, sem, false)
			continue
		}
		chunkIdx := r.pathToChunk[f]
		r.runJobWithSem(ctx, Job{Files: []string{f}, Chunk: chunkIdx, Solo: true}, false, sem)
	}
}

func (r *runner) executeSoloHost(ctx context.Context, id int, files []string, ctrl *soloControlServer, st *ShardState) jobOutcome {
	events := filepath.Join(r.dir, fmt.Sprintf("tester-%d.events.jsonl", id))
	spec := filepath.Join(r.dir, fmt.Sprintf("tester-%d.spec.json", id))
	logPath := filepath.Join(r.dir, fmt.Sprintf("tester-%d.log", id))
	out := jobOutcome{state: st, logPath: logPath}
	if err := ctx.Err(); err != nil {
		out.exitErr = err
		return out
	}
	concurrency := max(1, min(r.opts.Jobs, len(files)))
	b, _ := json.Marshal(map[string]any{"args": r.argsWithConcurrency(events, concurrency), "paths": files})
	if err := os.WriteFile(spec, b, 0o644); err != nil {
		out.exitErr = err
		return out
	}
	logf, err := os.Create(logPath)
	if err != nil {
		out.exitErr = err
		return out
	}
	defer logf.Close()

	cmdArgs := []string{
		"--disable-vm-service",
		"--enable-checked-mode",
		"--verify-entry-points",
		"--enable-software-rendering",
		"--skia-deterministic-rendering",
		"--non-interactive",
		"--packages=" + r.pc,
	}
	if r.env.ICUData != "" {
		cmdArgs = append([]string{"--icu-data-file-path=" + r.env.ICUData}, cmdArgs...)
	}
	cmdArgs = append(cmdArgs, r.rootDillPath())

	cmd := exec.Command(r.env.Tester, cmdArgs...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Dir = r.opts.Root
	cmd.Stdout, cmd.Stderr = logf, logf
	cmd.Env = append(r.env.testerEnviron(),
		"DARTGO_TEST_SPEC="+spec,
		"DARTGO_SOLO_CTRL="+ctrl.baseURL,
	)
	if err := startWatched(cmd); err != nil {
		out.exitErr = err
		return out
	}

	waitCh := make(chan error, 1)
	go func() { waitCh <- waitWatched(cmd) }()
	tail := &tailer{path: events, state: st, live: r.live, id: id}
	if r.resCache != nil {
		out.recorder = newSuiteRecorder()
		tail.recorder = out.recorder
	}
	defer tail.close()
	if r.merger != nil {
		tail.stream = r.merger.Stream(time.Since(r.startedAt).Milliseconds())
	}
	tick := time.NewTicker(25 * time.Millisecond)
	defer tick.Stop()
	last := time.Now()
	for {
		select {
		case out.exitErr = <-waitCh:
			out.exitCode = processExitCode(out.exitErr)
			killProcessGroup(cmd)
			tail.poll()
			return out
		case <-ctx.Done():
			killProcessGroup(cmd)
			out.exitErr = <-waitCh
			out.exitCode = processExitCode(out.exitErr)
			tail.poll()
			out.timedOut = false
			return out
		case <-tick.C:
			if tail.poll() {
				last = time.Now()
				if r.opts.FailFast && st.Counts().Failed > 0 {
					r.stopRun()
				}
			}
			if ctrl.waiting.Load() > 0 {
				last = time.Now()
			}
			if r.opts.IdleTimeout > 0 && time.Since(last) > r.opts.IdleTimeout {
				killProcessGroup(cmd)
				out.exitErr = <-waitCh
				out.exitCode = processExitCode(out.exitErr)
				tail.poll()
				out.timedOut = true
				return out
			}
		}
	}
}
