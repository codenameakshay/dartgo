package diagnostic

import "testing"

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
