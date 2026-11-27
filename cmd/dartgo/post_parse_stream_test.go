package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/parser"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func suitePostParseStream(data []byte, explicit map[string]bool) ([]byte, error) {
	f := &versionFeatures{explicit: explicit}
	result := scanner.Scan(data, parser.BuildScannerConfiguration(f), true, func(s *scanner.Utf8BytesScanner, version *scanner.Token) {
		f.major, f.minor, f.hasVersion = version.Major(), version.Minor(), true
		s.SetConfiguration(parser.BuildScannerConfiguration(f))
	}, false)
	var out []byte
	if parseUnit(&parser.NopListener{}, result.Tokens, f) {
		out = append(out, parserThrew...)
	}
	var tokens []*scanner.Token
	positions := map[*scanner.Token]int{}
	for token := result.Tokens; token != nil; token = token.Next {
		if _, seen := positions[token]; seen {
			return nil, fmt.Errorf("cycle before EOF at offset %d", token.Offset)
		}
		positions[token] = len(tokens)
		tokens = append(tokens, token)
		if token.IsEOF() {
			break
		}
	}
	appendPosition := func(token *scanner.Token) {
		if token == nil {
			out = append(out, "null\t"...)
		} else if pos, ok := positions[token]; ok {
			out = fmt.Appendf(out, "%d\t", pos)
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
		out = appendTokenLine(out, 'T', token)
	}
	return out, nil
}

func TestPostParseTokenStreamParity(t *testing.T) {
	sdk := os.Getenv("DARTGO_SDK")
	if sdk == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			t.Skip("no home directory")
		}
		sdk = filepath.Join(home, ".cache", "dartgo", "sdk")
	}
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
	for _, root := range []string{"pkg/front_end/parser_testcases", "tests/language"} {
		root := filepath.Join(sdk, root)
		if _, err := os.Stat(root); err != nil {
			t.Fatalf("required SDK corpus is unavailable: %s: %v", root, err)
		}
		cmd := exec.Command(dart, "--packages=.dart_tool/package_config.json", "bin/parse.dart", "stream-hash", root)
		cmd.Dir = oracle
		stdout, err := cmd.Output()
		if err != nil {
			if e, ok := err.(*exec.ExitError); ok {
				t.Fatalf("Dart stream oracle failed for %s: %v\n%s", root, err, e.Stderr)
			}
			t.Fatalf("Dart stream oracle failed for %s: %v", root, err)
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
			got, err := suitePostParseStream(data, folderExperiments(path, root))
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
				wantDump := exec.Command(dart, "--packages=.dart_tool/package_config.json", "bin/parse.dart", "stream-dump", path, root)
				wantDump.Dir = oracle
				dump, dumpErr := wantDump.Output()
				if dumpErr != nil {
					return fmt.Errorf("Dart stream dump %s: %w", path, dumpErr)
				}
				goLines, dartLines := strings.Split(string(got), "\n"), strings.Split(string(dump), "\n")
				for i := 0; i < len(goLines) && i < len(dartLines); i++ {
					if goLines[i] != dartLines[i] {
						t.Errorf("%s:%d: post-parse stream differs\nGo   %s\nDart %s", path, i+1, goLines[i], dartLines[i])
						return nil
					}
				}
				t.Errorf("%s: post-parse stream has %d Go lines and %d Dart lines", path, len(goLines)-1, len(dartLines)-1)
			}
			return nil
		})
		if walkErr != nil {
			t.Fatal(walkErr)
		}
		if total != len(want) {
			t.Errorf("%s: Go enumerated %d files, Dart enumerated %d", root, total, len(want))
		}
		t.Logf("%s: post-parse streams match for %d of %d files", root, matched, total)
	}
}
