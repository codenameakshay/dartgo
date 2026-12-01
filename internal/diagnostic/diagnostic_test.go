package diagnostic

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strconv"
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

// DARTGO_CODES_ORACLE accepts the output of oracle/bin/codes.dart for a
// row-by-row comparison. The default digest pins all analyzer fields and order
// without duplicating the generated table in a golden file. Lints belong to the
// lint package, not diagnostic.Codes.
func TestCodeTableMatchesOracle(t *testing.T) {
	var rows []string
	types := [...]string{"UNKNOWN", "COMPILE_TIME_ERROR", "HINT", "STATIC_WARNING", "SYNTACTIC_ERROR", "TODO", "LINT"}
	for _, c := range Codes {
		correction := "-"
		if c.Correction != "" {
			correction = strconv.Quote(c.Correction)
		}
		rows = append(rows, strings.Join([]string{c.Unique(), types[c.Type], c.Severity().Name(), strconv.Itoa(c.NumParameters), strconv.FormatBool(c.HasPublishedDocs), strconv.FormatBool(c.IsUnresolvedIdentifier), strconv.Quote(c.Problem), correction}, "\t"))
	}
	if path := os.Getenv("DARTGO_CODES_ORACLE"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var want []string
		for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
			fields := strings.SplitN(line, "\t", 3)
			if len(fields) == 3 && fields[0] == "code" {
				want = append(want, fields[2])
			}
		}
		if len(rows) != len(want) {
			t.Errorf("code table has %d entries, want %d", len(rows), len(want))
		}
		for i, row := range want {
			t.Run(strings.SplitN(row, "\t", 2)[0], func(t *testing.T) {
				if i >= len(rows) {
					t.Fatal("missing code")
				}
				if rows[i] != row {
					t.Errorf("row %d:\n got %s\nwant %s", i, rows[i], row)
				}
			})
		}
		return
	}
	const want = "c7c5a84f4ab5f1c0bbf54dfa54d031dfe96c75152c25dd08d55104adf6e1f316"
	got := fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(rows, "\n")+"\n")))
	if got != want {
		t.Fatalf("code table digest = %s, want %s; compare with DARTGO_CODES_ORACLE", got, want)
	}
}

func TestNewCodeArguments(t *testing.T) {
	tests := []struct {
		diagnostic LocatableDiagnostic
		message    string
	}{
		{AmbiguousImport.WithArguments()("class", "'a.dart' and 'b.dart'", "C"), "The class 'C' is defined in the libraries 'a.dart' and 'b.dart'."},
		{AmbiguousCommentReferencePrefix.WithArguments()("'a.dart' and 'b.dart'", "p"), "The prefix 'p' can't be used to reference a library, because it's used to import more than one library: 'a.dart' and 'b.dart'."},
		{DeprecatedMemberUseImplicitSuperConstructorInvocationWithMessage.WithArguments()("Use B instead.", "A"), "The implicitly invoked super constructor 'A' is deprecated and shouldn't be used. Use B instead."},
		{IncompatiblePluginSource.WithArguments()("other.yaml", "plugin"), "The plugin 'plugin' is specified with a different source in 'other.yaml'."},
	}
	for _, tt := range tests {
		t.Run(tt.diagnostic.DiagnosticCode().Unique(), func(t *testing.T) {
			r := NewReporter()
			r.Report(tt.diagnostic.AtOffset(1, 0))
			if got := r.Diagnostics[0].Message; got != tt.message {
				t.Fatalf("got %q, want %q", got, tt.message)
			}
		})
	}
}
