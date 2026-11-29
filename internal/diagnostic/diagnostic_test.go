package diagnostic

import (
	"bufio"
	"os"
	"strings"
	"testing"
)

func TestReporter(t *testing.T) {
	r := NewReporter()
	r.Report(CouldNotInfer.WithArguments()(" detail", "T").AtOffset(2, 5))
	r.Report(CouldNotInfer.WithArguments()(" detail", "T").AtOffset(2, 5))
	r.SetLockLevel(1)
	r.Report(UnusedImport.WithArguments()("a").AtOffset(1, 1))
	r.SetLockLevel(0)
	r.Report(UnusedImport.WithArguments()("dart:async").WithContextMessages([]DiagnosticMessage{{Message: "m"}}).AtOffset(3, 0))
	if len(r.Diagnostics) != 2 {
		t.Fatalf("got %d diagnostics, want 2", len(r.Diagnostics))
	}
	d := r.Diagnostics[0]
	if d.Message != "Couldn't infer type parameter 'T'. detail" || d.Offset != 5 || d.Length != 2 {
		t.Errorf("got %+v", d)
	}
	u := r.Diagnostics[1]
	if u.Code.Unique() != "unused_import" || u.Message != "Unused import: 'dart:async'." || u.Correction != "Try removing the import directive." || len(u.ContextMessages) != 1 {
		t.Errorf("got %+v", u)
	}
	var nilReporter *Reporter
	nilReporter.Report(UnusedImport.WithArguments()("a").AtOffset(1, 1))
}

func TestCodeTableMatchesOracleOrderAndSeverity(t *testing.T) {
	f, err := os.Open("../../testdata/fixtures/diagnostic_codes.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scan := bufio.NewScanner(f)
	i := 0
	for scan.Scan() {
		row := strings.SplitN(scan.Text(), "\t", 6)
		if row[0] != "code" {
			continue
		}
		if i >= len(Codes) {
			t.Fatalf("missing diagnostic %s at index %d", row[2], i)
		}
		if got := Codes[i]; got.Unique() != row[2] || got.Severity().Name() != row[4] {
			t.Fatalf("Codes[%d] = %s %s, want %s %s", i, got.Unique(), got.Severity().Name(), row[2], row[4])
		}
		i++
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	if i != len(Codes) {
		t.Fatalf("code table has %d entries, want %d", len(Codes), i)
	}
}
