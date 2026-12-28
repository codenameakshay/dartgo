// Package replay answers a repeated `dartgo analyze` or `dartgo format` run, or a
// `dartgo test` run with the result cache on, from the record of an earlier one, when no
// input of that run changed (see package stamp).
//
// A record holds what the run printed and its exit code. Only runs without side effects
// are recorded, so printing the same bytes again is all there is to do.
package replay

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/codenameakshay/dartgo/internal/stamp"
)

const (
	kind = "run"
	// maxOutput bounds the recorded output. A run that prints more is not recorded.
	maxOutput = 4 << 20
)

// segment is a piece of output. When decimals is not 0 it stands for the time the run
// took, printed with that many decimals.
type segment struct {
	fd       byte // 1 stdout, 2 stderr
	decimals byte
	text     []byte
}

func runKey(args []string) (string, bool) {
	// The physical directory: getcwd does not trust $PWD.
	cwd, err := syscall.Getwd()
	if err != nil {
		return "", false
	}
	// Commands resolve paths such as ../x against $PWD, which can go through a link.
	logical, err := os.Getwd()
	if err != nil {
		return "", false
	}
	// test picks its reporter by whether stdout is a device, which /dev/null also is.
	stdout := "file"
	if st, err := os.Stdout.Stat(); err == nil && st.Mode()&os.ModeCharDevice != 0 {
		stdout = "device"
	}
	return stamp.Key(cwd, logical, stdout, stamp.Environ(), stamp.Key(args...)), true
}

// Try prints the recorded output of the command args and returns its exit code. ok is
// false, and nothing is printed, when there is no record that still holds.
func Try(args []string) (code int, ok bool) {
	if len(args) == 0 || args[0] != "analyze" && args[0] != "format" && args[0] != "test" && args[0] != "custom_lint" {
		return 0, false
	}
	start := time.Now()
	// On a terminal analyze and test show progress, and analyze wraps lines to the window.
	if args[0] != "format" && stamp.IsTerminal(os.Stdout) {
		return 0, false
	}
	dir := stamp.Dir()
	if dir == "" {
		return 0, false
	}
	key, ok := runKey(args)
	if !ok {
		return 0, false
	}
	payload, ok := stamp.Load(dir, kind, key)
	if !ok {
		return 0, false
	}
	code, segments, ok := decode(payload)
	if !ok {
		return 0, false
	}
	for _, s := range segments {
		f := os.Stdout
		if s.fd == 2 {
			f = os.Stderr
		}
		if s.decimals != 0 {
			ms := time.Since(start).Milliseconds()
			s.text = strconv.AppendFloat(nil, float64(ms)/1000, 'f', int(s.decimals), 64)
		}
		f.Write(s.text)
	}
	return code, true
}

// Recorder records a run while it happens. A nil *Recorder does nothing.
type Recorder struct {
	*stamp.Set // the files the run depends on
	dir, key   string

	mu       sync.Mutex
	segments []segment
	size     int
}

// Record starts recording the command args, or returns nil when records are off. Call it
// before the command reads anything.
func Record(args []string) *Recorder {
	dir := stamp.Dir()
	if dir == "" {
		return nil
	}
	key, ok := runKey(args)
	if !ok {
		return nil
	}
	return &Recorder{Set: stamp.NewSet(), dir: dir, key: key}
}

// Inputs returns the set to add the run's files to; nil when r is nil.
func (r *Recorder) Inputs() *stamp.Set {
	if r == nil {
		return nil
	}
	return r.Set
}

// Stdout and Stderr return writers that also record what is written to w.
func (r *Recorder) Stdout(w io.Writer) io.Writer { return r.tee(1, w) }
func (r *Recorder) Stderr(w io.Writer) io.Writer { return r.tee(2, w) }

func (r *Recorder) tee(fd byte, w io.Writer) io.Writer {
	if r == nil {
		return w
	}
	return &tee{r, fd, w}
}

type tee struct {
	r  *Recorder
	fd byte
	w  io.Writer
}

func (t *tee) Write(p []byte) (int, error) {
	r := t.r
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.Rejected() {
		if r.size += len(p); r.size > maxOutput {
			r.Reject()
			r.segments = nil
		} else if n := len(r.segments); n > 0 && r.segments[n-1].fd == t.fd {
			r.segments[n-1].text = append(r.segments[n-1].text, p...)
		} else {
			r.segments = append(r.segments, segment{fd: t.fd, text: bytes.Clone(p)})
		}
	}
	n, err := t.w.Write(p)
	if err != nil {
		r.Reject() // a buffered writer above this one drops the rest of the output
	}
	return n, err
}

// Elapsed says that seconds, in the last place the output has before+seconds, is the time
// the run took. A replay prints its own time there.
func (r *Recorder) Elapsed(before, seconds string, decimals int) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := len(r.segments) - 1; i >= 0; i-- {
		s := r.segments[i]
		at := bytes.LastIndex(s.text, []byte(before+seconds))
		if at < 0 {
			continue
		}
		at += len(before)
		tail := append([]segment{
			{fd: s.fd, text: s.text[:at]},
			{fd: s.fd, decimals: byte(decimals)},
			{fd: s.fd, text: s.text[at+len(seconds):]},
		}, r.segments[i+1:]...)
		r.segments = append(r.segments[:i], tail...)
		return
	}
	r.Reject() // a time that cannot be found would be replayed as it was
}

// Save stores the record. Call it when the command is done and has printed everything.
func (r *Recorder) Save(code int) {
	if r == nil || r.Rejected() {
		return
	}
	stamp.Save(r.dir, kind, r.key, r.Set, encode(code, r.segments))
}

func encode(code int, segments []segment) []byte {
	b := []byte{byte(code)}
	for _, s := range segments {
		b = append(b, s.fd, s.decimals)
		b = binary.LittleEndian.AppendUint32(b, uint32(len(s.text)))
		b = append(b, s.text...)
	}
	return b
}

func decode(b []byte) (int, []segment, bool) {
	if len(b) == 0 {
		return 0, nil, false
	}
	code := int(b[0])
	var segments []segment
	for b = b[1:]; len(b) > 0; {
		if len(b) < 6 {
			return 0, nil, false
		}
		s := segment{fd: b[0], decimals: b[1]}
		n := int(binary.LittleEndian.Uint32(b[2:]))
		if b = b[6:]; n > len(b) {
			return 0, nil, false
		}
		s.text, b = b[:n], b[n:]
		segments = append(segments, s)
	}
	return code, segments, true
}
