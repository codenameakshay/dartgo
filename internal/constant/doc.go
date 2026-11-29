// Package constant is the analyzer's constant evaluation (dart/constant): the
// DartObjectImpl values, ConstantEvaluationEngine, ConstantVisitor and the
// dependency walk that model.ComputeConstants runs.
//
// The files came from tool/portgen (unit tool/portgen/units/constant.json, then
// postgen.py, fixerrs.py and gendiag.py in this directory) and carry hand fixes on
// top; hand*.go, compute.go and has_type.go are written by hand.
package constant
