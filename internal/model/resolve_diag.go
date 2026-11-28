package model

// DiagnosticReporter is what the resolver asks of the analyzer's reporter. The
// resolution output does not depend on diagnostics; a nil reporter drops them.
type DiagnosticReporter interface {
	Source() Source
	LockLevel() int
	SetLockLevel(level int)
	ReportDiagnostic(d Diagnostic)
	AtNode(node SyntacticEntity, code any, arguments []any, contextMessages any)
}

func (d LocatableDiagnostic) WithContextMessages(messages any) LocatableDiagnostic { return d }

func (d LocatableDiagnostic) AtOffset(length, offset int) Diagnostic {
	return reportedDiagnostic{LocatableDiagnostic: d}
}

func (d LocatableDiagnostic) AtSourceRange(r any) Diagnostic {
	return reportedDiagnostic{LocatableDiagnostic: d}
}

// DiagnosticReporterBase is a reporter that drops everything; embed it to
// implement only the methods a reporter needs.
type DiagnosticReporterBase struct{ lockLevel int }

func (*DiagnosticReporterBase) Source() Source                          { return nil }
func (r *DiagnosticReporterBase) LockLevel() int                        { return r.lockLevel }
func (r *DiagnosticReporterBase) SetLockLevel(level int)                { r.lockLevel = level }
func (*DiagnosticReporterBase) ReportDiagnostic(d Diagnostic)           {}
func (*DiagnosticReporterBase) AtNode(SyntacticEntity, any, []any, any) {}
