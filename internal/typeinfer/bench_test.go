package typeinfer

import "testing"

const benchNodesPerUnit = 21

func benchProgram(units int) []ProtoStatement {
	var stmts []ProtoStatement
	for i := 0; i < units; i++ {
		x := NewVar("x", nil, false, nil)
		stmts = append(stmts,
			Declare(x, nil, Expr("int?"), false, false, rtPtr("int?")),
			If_(x.NotEq(NullLiteral_()), []ProtoStatement{
				While_(Expr("bool"), []ProtoStatement{
					x.Write(Expr("int?")),
					If_(x.Is_("int", false), []ProtoStatement{Expr("int")}, nil),
				}),
			}, []ProtoStatement{Expr("int")}),
			Try_([]ProtoStatement{
				If_(Expr("bool"), []ProtoStatement{x.As_("int")}, nil),
			}).Finally_([]ProtoStatement{Expr("int")}),
		)
	}
	return stmts
}

func benchHarness(b *testing.B, units int) {
	nodes := units * benchNodesPerUnit
	b.ReportAllocs()
	b.StopTimer()
	for i := 0; i < b.N; i++ {
		TypeRegistry_init()
		h := NewFlowAnalysisTestHarness()
		stmts := benchProgram(units)
		b.StartTimer()
		h.Run(stmts, nil, false, map[string]struct{}{})
		b.StopTimer()
		TypeRegistry_uninit()
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(nodes), "ns/node")
}

func BenchmarkHarnessRun100(b *testing.B)  { benchHarness(b, 100) }
func BenchmarkHarnessRun1000(b *testing.B) { benchHarness(b, 1000) }
