package main

import (
	"io"
	"os"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"
)

// Terminal output of `flutter analyze` (flutter_tools 3.47.8): the progress
// spinner, ANSI colors and text wrapping. A nil *termInfo means stdout is not
// a terminal, and then every method gives the plain text.

type termInfo struct {
	color   bool // AnsiTerminal.supportsColor
	columns int  // OutputPreferences.wrapColumn
	emoji   bool // AnsiTerminal.supportsEmoji
	style   int  // AnsiTerminal.preferredStyle
}

// analyzeTerm decides if w is a terminal. Tests replace it.
var analyzeTerm = detectTerm

// detectTerm mirrors stdout.hasTerminal (isatty), stdout.terminalColumns,
// Platform.stdoutSupportsAnsi and the NO_COLOR check of AnsiTerminal.supportsColor.
// ponytail: a window of 0 columns is used as is, like Dart; Windows is not supported.
func detectTerm(w io.Writer) *termInfo {
	f, ok := w.(*os.File)
	if !ok {
		return nil
	}
	var ws [4]uint16 // struct winsize: rows, cols, xpixel, ypixel
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&ws))); e != 0 {
		return nil
	}
	// ponytail: Dart's native check is assumed to be "TERM is set and is not dumb".
	termEnv, hasTerm := os.LookupEnv("TERM")
	_, noColor := os.LookupEnv("NO_COLOR")
	return &termInfo{
		color:   hasTerm && termEnv != "dumb" && !noColor,
		columns: int(ws[1]),
		emoji:   true,
		style:   preferredStyle(time.Now()),
	}
}

// preferredStyle is AnsiTerminal.preferredStyle: Dart weekday - 1 on Monday to
// Friday, else the hour + 5.
func preferredStyle(now time.Time) int {
	if wd := (int(now.Weekday())+6)%7 + 1; wd <= 5 {
		return wd - 1
	}
	return now.Hour() + 5
}

const (
	ansiRed         = "\x1b[31m"
	ansiYellow      = "\x1b[33m"
	ansiResetColor  = "\x1b[39m"
	statusPadding   = 59 // kDefaultStatusPadding
	spinnerMargin   = 5 + 8 - 1
	spinnerInterval = 100 * time.Millisecond
)

// ansiColor is AnsiTerminal.color: each line is colored on its own, and the color
// restarts after an embedded reset. The caller checks supportsColor.
func ansiColor(message, code string) string {
	if message == "" {
		return message
	}
	var b strings.Builder
	for _, line := range strings.Split(message, "\n") {
		line = strings.ReplaceAll(line, ansiResetColor, ansiResetColor+code)
		b.WriteString(code + line + ansiResetColor + "\n")
	}
	// Do not add a new newline to the colored text.
	if s := b.String(); !strings.HasSuffix(message, "\n") {
		return s[:len(s)-1]
	}
	return b.String()
}

// status is Logger.printStatus(message) for stdout, newline included.
func (t *termInfo) status(message string) string {
	if t == nil {
		return message + "\n"
	}
	return wrapText(message, t.columns, true, 0) + "\n"
}

// errorLine is Logger.printError(message) for stderr, newline included.
func (t *termInfo) errorLine(message string) string {
	if t == nil {
		return message + "\n"
	}
	message = wrapText(message, t.columns, true, 0)
	if t.color {
		message = ansiColor(message, ansiRed)
	}
	return message + "\n"
}

// diagnostic is logger.printStatus(error.toString(), hangingIndent: 7), where
// AnalysisError.toString colors the severity word (colorSeverity).
func (t *termInfo) diagnostic(e finalItem) string {
	line := strings.TrimSuffix(finalLine(e), "\n")
	if t == nil {
		return line + "\n"
	}
	if t.color {
		pad := len(line) - len(strings.TrimLeft(line, " "))
		name, rest, _ := strings.Cut(line[pad:], " ")
		switch name {
		case "error":
			name = ansiColor(name, ansiRed)
		case "warning":
			name = ansiColor(name, ansiYellow)
		}
		line = line[:pad] + name + " " + rest
	}
	return wrapText(line, t.columns, true, 7) + "\n"
}

// startProgress is logger.startProgress. It writes the message at once and, with
// color, animates a spinner. The returned func is Status.cancel.
func (t *termInfo) startProgress(w io.Writer, message string) (cancel func()) {
	margin := 5
	if t.color {
		margin = spinnerMargin
	}
	io.WriteString(w, padRight16(message, statusPadding)+strings.Repeat(" ", margin))
	if !t.color { // SummaryStatus
		return func() { io.WriteString(w, "\n") }
	}
	s := newSpinner(w, t)
	s.tick()
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(spinnerInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				s.tick()
			case <-stop:
				return
			}
		}
	}()
	return func() {
		close(stop)
		<-done
		s.clear()
		io.WriteString(w, "\n")
	}
}

func padRight16(s string, width int) string {
	return s + strings.Repeat(" ", max(0, width-len(utf16.Encode([]rune(s)))))
}

// spinner is AnonymousSpinnerStatus without the slow warning.
type spinner struct {
	w     io.Writer
	anim  []rune
	ticks int
	last  int // runes in the frame on screen
}

// newSpinner is AnonymousSpinnerStatus._selectAnimation.
func newSpinner(w io.Writer, t *termInfo) *spinner {
	list := asciiAnimations
	if t.emoji {
		list = emojiAnimations
	}
	return &spinner{w: w, anim: []rune(list[t.style%len(list)])}
}

// tick is AnonymousSpinnerStatus._callback.
func (s *spinner) tick() {
	back := strings.Repeat("\b", s.last)
	s.ticks++
	frame := string(s.anim[s.ticks%len(s.anim)])
	s.last = utf8.RuneCountInString(frame)
	io.WriteString(s.w, back+frame)
}

// clear is AnonymousSpinnerStatus._clear on finish.
func (s *spinner) clear() {
	n := s.last
	io.WriteString(s.w, strings.Repeat("\b", n)+strings.Repeat(" ", n)+strings.Repeat("\b", n))
	s.last = 0
}

var asciiAnimations = []string{`-\|/`}

var emojiAnimations = []string{
	"⣾⣽⣻⢿⡿⣟⣯⣷",                 // counter-clockwise
	"⣾⣷⣯⣟⡿⢿⣻⣽",                 // clockwise
	"⣾⣷⣯⣟⡿⢿⣻⣽⣷⣾⣽⣻⢿⡿⣟⣯⣷",        // bouncing clockwise and counter-clockwise
	"⣾⣷⣯⣽⣻⣟⡿⢿⣻⣟⣯⣽",             // snaking
	"⣾⣽⣻⢿⣿⣷⣯⣟⡿⣿",               // alternating rain
	"⣀⣠⣤⣦⣶⣾⣿⡿⠿⠻⠛⠋⠉⠙⠛⠟⠿⢿⣿⣷⣶⣴⣤⣄", // crawl up and down, large
	"⠙⠚⠖⠦⢤⣠⣄⡤⠴⠲⠓⠋",             // crawl up and down, small
	"⣀⡠⠤⠔⠒⠊⠉⠑⠒⠢⠤⢄",             // crawl up and down, tiny
	"⡀⣄⣦⢷⠻⠙⠈⠀⠁⠋⠟⡾⣴⣠⢀⠀",         // slide up and down
	"⠙⠸⢰⣠⣄⡆⠇⠋",                 // clockwise line
	"⠁⠈⠐⠠⢀⡀⠄⠂",                 // clockwise dot
	"⢇⢣⢱⡸⡜⡎",                   // vertical wobble up
	"⡇⡎⡜⡸⢸⢱⢣⢇",                 // vertical wobble down
	"⡀⣀⣐⣒⣖⣶⣾⣿⢿⠿⠯⠭⠩⠉⠁⠀",         // swirl
	"⠁⠐⠄⢀⢈⢂⢠⣀⣁⣐⣄⣌⣆⣤⣥⣴⣼⣶⣷⣿⣾⣶⣦⣤⣠⣀⡀⠀⠀",                                    // snowing and melting
	"⠁⠋⠞⡴⣠⢀⠀⠈⠙⠻⢷⣦⣄⡀⠀⠉⠛⠲⢤⢀⠀",                                            // falling water
	"⠄⡢⢑⠈⠀⢀⣠⣤⡶⠞⠋⠁⠀⠈⠙⠳⣆⡀⠀⠆⡷⣹⢈⠀⠐⠪⢅⡀⠀",                                    // fireworks
	"⠐⢐⢒⣒⣲⣶⣷⣿⡿⡷⡧⠧⠇⠃⠁⠀⡀⡠⡡⡱⣱⣳⣷⣿⢿⢯⢧⠧⠣⠃⠂⠀⠈⠨⠸⠺⡺⡾⡿⣿⡿⡷⡗⡇⡅⡄⠄⠀⡀⡐⣐⣒⣓⣳⣻⣿⣾⣼⡼⡸⡘⡈⠈⠀", // fade
	"⢸⡯⠭⠅⢸⣇⣀⡀⢸⣇⣸⡇⠈⢹⡏⠁⠈⢹⡏⠁⢸⣯⣭⡅⢸⡯⢕⡂⠀⠀",                                   // text crawl
}

// wrapText is base/utils.dart wrapText without the unused indent. It works on
// UTF-16 code units, like Dart strings.
func wrapText(text string, columnWidth int, shouldWrap bool, hangingIndent int) string {
	if text == "" {
		return ""
	}
	var result []string
	for _, line := range strings.Split(text, "\n") {
		u := utf16.Encode([]rune(line))
		trimmed := trimU16(u, true, false)
		leading := u[:len(u)-len(trimmed)]
		var notIndented [][]uint16
		if hangingIndent != 0 {
			// Wrap the first line at one width and the rest at another.
			first := wrapLines(trimmed, columnWidth-len(leading), shouldWrap)
			notIndented = [][]uint16{first[0]}
			trimmed = trimU16(trimmed[len(first[0]):], true, false)
			if len(trimmed) > 0 {
				notIndented = append(notIndented, wrapLines(trimmed, columnWidth-len(leading)-hangingIndent, shouldWrap)...)
			}
		} else {
			notIndented = wrapLines(trimmed, columnWidth-len(leading), shouldWrap)
		}
		hanging := ""
		for _, l := range notIndented {
			if len(l) == 0 { // no lines with just whitespace
				result = append(result, "")
				continue
			}
			prefix := utf16.Decode(append(utf16.Encode([]rune(hanging)), leading...))
			if len(prefix) > columnWidth-10 { // kMinColumnWidth
				prefix = prefix[:max(columnWidth-10, 0)]
			}
			result = append(result, string(prefix)+string(utf16.Decode(l)))
			hanging = strings.Repeat(" ", hangingIndent)
		}
	}
	return strings.Join(result, "\n")
}

// ansiRun is a visible character with the ANSI codes next to it (_AnsiRun).
type ansiRun struct{ original, char []uint16 }

// splitWithCodes is the local function of _wrapTextAsLines. Like the Dart regex
// (\u001b\[[0-9;]*m|.), it drops line terminators and treats a match shorter
// than 4 units as a character, so "\x1b[m" counts as one.
func splitWithCodes(in []uint16) []ansiRun {
	var runs []ansiRun
	var cur []uint16
	for i := 0; i < len(in); {
		n := 1
		if in[i] == 0x1b && i+1 < len(in) && in[i+1] == '[' {
			j := i + 2
			for j < len(in) && (in[j] >= '0' && in[j] <= '9' || in[j] == ';') {
				j++
			}
			if j < len(in) && in[j] == 'm' {
				n = j + 1 - i
			}
		}
		if c := in[i]; n == 1 && (c == '\n' || c == '\r' || c == 0x2028 || c == 0x2029) {
			i++
			continue
		}
		cur = append(cur, in[i:i+n]...)
		if n < 4 {
			runs = append(runs, ansiRun{cur, in[i : i+n]})
			cur = nil
		}
		i += n
	}
	if len(cur) > 0 {
		if len(runs) > 0 {
			runs[len(runs)-1].original = append(runs[len(runs)-1].original, cur...)
		} else {
			runs = []ansiRun{{cur, nil}}
		}
	}
	return runs
}

// wrapLines is _wrapTextAsLines for a text without newlines.
func wrapLines(text []uint16, columnWidth int, shouldWrap bool) [][]uint16 {
	if len(text) == 0 {
		return [][]uint16{nil}
	}
	eff := max(columnWidth, 10)
	if len(text) <= eff || !shouldWrap {
		return [][]uint16{text}
	}
	runs := splitWithCodes(text)
	if len(runs) <= eff {
		return [][]uint16{text}
	}
	join := func(from, to int) []uint16 {
		var b []uint16
		for _, r := range runs[from:to] {
			b = append(b, r.original...)
		}
		return trimU16(b, true, true)
	}
	var result [][]uint16
	start, lastSpace := 0, -1
	for i := 0; i < len(runs); i++ {
		if len(runs[i].char) > 0 && isSpaceRun(runs[i]) {
			lastSpace = i
		}
		if i-start >= eff {
			// Back up to the last whitespace, or split where we are.
			if lastSpace >= 0 {
				i = lastSpace
			}
			result = append(result, join(start, i))
			for i < len(runs) && isSpaceRun(runs[i]) {
				i++
			}
			start, lastSpace = i, -1
		}
	}
	return append(result, join(start, len(runs)))
}

func isSpaceRun(r ansiRun) bool {
	return len(r.char) > 0 && isSpaceU16(r.char[0])
}

// isSpaceU16 is _isWhitespace.
func isSpaceU16(c uint16) bool {
	return c >= 9 && c <= 13 || c == 0x20 || c == 0x85 || c == 0x1680 || c == 0x180E ||
		c >= 0x2000 && c <= 0x200A || c == 0x2028 || c == 0x2029 || c == 0x202F ||
		c == 0x205F || c == 0x3000 || c == 0xFEFF
}

// trimU16 is String.trimLeft/trim, which also strips U+00A0.
func trimU16(u []uint16, left, right bool) []uint16 {
	space := func(c uint16) bool { return isSpaceU16(c) || c == 0xA0 }
	for left && len(u) > 0 && space(u[0]) {
		u = u[1:]
	}
	for right && len(u) > 0 && space(u[len(u)-1]) {
		u = u[:len(u)-1]
	}
	return u
}
