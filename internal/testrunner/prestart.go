package testrunner

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// prestarted is a tester started before its tests compiled. It boots, loads
// root.dill and warms up, then waits on stdin for its spec (see awaitGo in
// GenerateRoot).
type prestarted struct {
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	waitCh  chan error
	spec    string
	events  string
	logPath string
}

func (p *prestarted) kill() {
	killProcessGroup(p.cmd)
	<-p.waitCh
}

// prestart starts n idle testers for later jobs. A cold run compiles the
// tests for seconds after root.dill is ready; the testers boot meanwhile.
func (r *runner) prestart(ctx context.Context, n int, warm string) {
	for i := range n {
		if ctx.Err() != nil {
			return
		}
		base := filepath.Join(r.dir, fmt.Sprintf("prestart-%d", i))
		spec, logPath := base+".spec.json", base+".log"
		logf, err := os.Create(logPath)
		if err != nil {
			return
		}
		cmd := r.testerCmd(logf, "DARTGO_TEST_SPEC="+spec, "DARTGO_PRESTART="+warm)
		stdin, err := cmd.StdinPipe()
		if err == nil {
			err = cmd.Start()
		}
		logf.Close()
		if err != nil {
			return
		}
		p := &prestarted{cmd: cmd, stdin: stdin, waitCh: make(chan error, 1), spec: spec, events: base + ".events.jsonl", logPath: logPath}
		go func() { p.waitCh <- cmd.Wait() }()
		r.mu.Lock()
		closed := r.preClosed
		if !closed {
			r.pre = append(r.pre, p)
		}
		r.mu.Unlock()
		if closed {
			p.kill()
			return
		}
	}
}

// goPrestarted hands an idle prestarted tester its spec, built for the
// tester's events file, and returns it, or returns nil when none is left.
func (r *runner) goPrestarted(spec func(events string) any) *prestarted {
	for {
		r.mu.Lock()
		if len(r.pre) == 0 {
			r.mu.Unlock()
			return nil
		}
		p := r.pre[0]
		r.pre = r.pre[1:]
		r.mu.Unlock()
		b, _ := json.Marshal(spec(p.events))
		err := os.WriteFile(p.spec, b, 0o644)
		if err == nil {
			_, err = p.stdin.Write([]byte("\n"))
		}
		_ = p.stdin.Close()
		if err == nil {
			return p
		}
		p.kill() // it died while idle: start a fresh one instead
	}
}

// closePrestarted ends the testers that got no work: end of input makes them
// exit 0; a tester still busy after a second is killed.
func (r *runner) closePrestarted() {
	r.mu.Lock()
	idle := r.pre
	r.pre, r.preClosed = nil, true
	r.mu.Unlock()
	for _, p := range idle {
		_ = p.stdin.Close()
	}
	for _, p := range idle {
		select {
		case <-p.waitCh:
		case <-time.After(time.Second):
			p.kill()
		}
		killProcessGroup(p.cmd)
	}
}
