package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/parser"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func suitePostParseStream(data []byte, explicit map[string]bool) ([]byte, error) {
	result, f := scanParserSuite(data, explicit)
	head := result.Tokens.Previous
	var out []byte
	if parseUnit(&parser.NopListener{}, result.Tokens, f) {
		out = append(out, parserThrew...)
	}
	var tokens []*scanner.Token
	positions := map[*scanner.Token]int{}
	first := result.Tokens
	if head != nil {
		first = head.Next
	}
	for token := first; token != nil; token = token.Next {
		if _, seen := positions[token]; seen {
			return nil, fmt.Errorf("cycle before EOF at offset %d", token.Offset)
		}
		positions[token] = len(tokens)
		tokens = append(tokens, token)
		if token.IsEOF() {
			if token.Next != token {
				return nil, fmt.Errorf("EOF at offset %d does not point to itself", token.Offset)
			}
			break
		}
	}
	if len(tokens) == 0 || !tokens[len(tokens)-1].IsEOF() {
		return nil, fmt.Errorf("token stream ended before EOF")
	}
	appendPosition := func(token *scanner.Token) {
		if token == nil {
			out = append(out, "null\t"...)
		} else if pos, ok := positions[token]; ok {
			out = append(strconv.AppendInt(out, int64(pos), 10), '\t')
		} else {
			out = append(out, "-1\t"...)
		}
	}
	for _, token := range tokens {
		for comment := token.PrecedingComments(); comment != nil; comment = comment.Next {
			out = appendTokenLine(out, 'C', comment)
		}
		appendPosition(token.Previous)
		appendPosition(token.EndGroup())
		appendPosition(token.BeforeSynthetic())
		out = appendTokenLine(out, 'T', token)
		if replaced := token.ReplacedToken(); replaced != nil {
			out = appendTokenLine(out, 'R', replaced)
		}
	}
	return out, nil
}

func TestPostParseTokenStreamParity(t *testing.T) {
	checkParserCorpus(t, "stream", suitePostParseStream)
}

func checkParserCorpus(t *testing.T, mode string, goDump func([]byte, map[string]bool) ([]byte, error)) {
	t.Helper()
	sdk := os.Getenv("DARTGO_SDK")
	if sdk == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			t.Skip("no home directory")
		}
		sdk = filepath.Join(home, ".cache", "dartgo", "sdk")
	}
	if _, err := os.Stat(sdk); err != nil {
		t.Skip("Dart SDK checkout not found:", sdk)
	}
	skipUnlessPinnedSDKCheckout(t, sdk)
	dart := filepath.Join(sdk, "bin", "dart")
	if _, err := os.Stat(dart); err != nil {
		dart, err = exec.LookPath("dart")
		if err != nil {
			t.Skip("Dart executable not found in the SDK checkout or PATH")
		}
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	oracle := filepath.Join(cwd, "..", "..", "oracle")
	if _, err := os.Stat(filepath.Join(oracle, ".dart_tool", "package_config.json")); os.IsNotExist(err) {
		t.Skip("Dart oracle dependencies are unavailable; run dart pub get in", oracle)
	} else if err != nil {
		t.Fatal(err)
	}
	for _, root := range []string{"pkg/front_end/parser_testcases", "tests/language"} {
		root := filepath.Join(sdk, root)
		if _, err := os.Stat(root); os.IsNotExist(err) {
			t.Skip("Dart SDK corpus is unavailable:", root)
		} else if err != nil {
			t.Fatalf("required SDK corpus is unavailable: %s: %v", root, err)
		}
		cmd := exec.Command(dart, "--packages=.dart_tool/package_config.json", "bin/parse.dart", mode+"-hash", root)
		cmd.Dir = oracle
		stdout, err := cmd.Output()
		if err != nil {
			if e, ok := err.(*exec.ExitError); ok {
				t.Fatalf("Dart %s oracle failed for %s: %v\n%s", mode, root, err, e.Stderr)
			}
			t.Fatalf("Dart %s oracle failed for %s: %v", mode, root, err)
		}
		want := map[string]string{}
		for _, line := range strings.Split(strings.TrimSpace(string(stdout)), "\n") {
			if line == "" {
				continue
			}
			fields := strings.Split(line, "\t")
			if len(fields) != 3 {
				t.Fatalf("malformed Dart stream hash row %q", line)
			}
			want[filepath.FromSlash(fields[0])] = fields[2]
		}
		matched, total, mismatches := 0, 0, 0
		walkErr := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil || !entry.Type().IsRegular() || !strings.HasSuffix(path, ".dart") {
				return walkErr
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			total++
			got, err := goDump(data, folderExperiments(path, root))
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			sum := sha256.Sum256(got)
			if hex.EncodeToString(sum[:]) == want[rel] {
				matched++
			} else {
				mismatches++
				if mismatches > 10 {
					return nil
				}
				wantDump := exec.Command(dart, "--packages=.dart_tool/package_config.json", "bin/parse.dart", mode+"-dump", path, root)
				wantDump.Dir = oracle
				dump, dumpErr := wantDump.Output()
				if dumpErr != nil {
					return fmt.Errorf("Dart %s dump %s: %w", mode, path, dumpErr)
				}
				goLines, dartLines := strings.Split(string(got), "\n"), strings.Split(string(dump), "\n")
				for i := 0; i < len(goLines) && i < len(dartLines); i++ {
					if goLines[i] != dartLines[i] {
						t.Errorf("%s:%d: %s differs\nGo   %s\nDart %s", path, i+1, mode, goLines[i], dartLines[i])
						return nil
					}
				}
				t.Errorf("%s: %s has %d Go lines and %d Dart lines", path, mode, len(goLines)-1, len(dartLines)-1)
			}
			return nil
		})
		if walkErr != nil {
			t.Fatal(walkErr)
		}
		if total != len(want) {
			t.Errorf("%s: Go enumerated %d files, Dart enumerated %d", root, total, len(want))
		}
		t.Logf("%s: %s matches for %d of %d files", root, mode, matched, total)
	}
}
