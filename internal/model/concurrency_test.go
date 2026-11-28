package model

import (
	"fmt"
	"sync"
	"testing"
)

func concurrencyWorld(t *testing.T) (AbstractTypeSystemTest, []TypeImpl) {
	x := NewIsAssignableToTest()
	x.SetUp()
	x.BuildTestLibrary(
		[]ClassSpec{
			NewClassSpec("class A", nil, nil),
			NewClassSpec("class B extends A", nil, nil),
			NewClassSpec("class C extends B implements Comparable<C>", nil, nil),
			NewClassSpec("class D<T> extends A implements Iterable<T>", nil, []MethodSpec{NewMethodSpec("T get(int i)")}),
		},
		nil, nil, nil, nil, []string{"dart:core", "dart:async"}, nil, nil)
	specs := []string{
		"int", "num", "double", "Object", "Object?", "Null", "Never", "dynamic", "void",
		"A", "B", "C", "A?", "B?", "D<int>", "D<num>", "D<B>", "List<int>", "List<num>", "Iterable<int>",
		"Future<int>", "FutureOr<int>", "FutureOr<num?>", "Map<String, int>", "Map<String, num>",
		"int Function(int)", "num Function(int)", "int Function(num)", "(int, String)", "(num, String)",
	}
	var types []TypeImpl
	for _, s := range specs {
		types = append(types, x.ParseType(s, nil))
	}
	return x, types
}

type queryResults struct {
	subtype []bool
	lub     []string
	members []string
}

func runQueries(x AbstractTypeSystemTest, types []TypeImpl, offset int) queryResults {
	ts := x.TypeSystem()
	var r queryResults
	n := len(types)
	for k := 0; k < n*n; k++ {
		i := (k + offset) % (n * n)
		a, b := types[i/n], types[i%n]
		r.subtype = append(r.subtype, ts.IsSubtypeOf(a, b))
		r.lub = append(r.lub, ts.LeastUpperBound(a, b).GetDisplayString(false, true))
	}
	im := x.TestLibrary().Session().(AnalysisSessionImpl).InheritanceManager()
	for _, name := range []string{"A", "B", "C", "D"} {
		c := x.ClassElement(name)
		var names []string
		for _, e := range im.GetInterface(c).Map().Keys() {
			names = append(names, fmt.Sprint(e))
		}
		r.members = append(r.members, fmt.Sprint(len(names)))
	}
	return r
}

func TestConcurrentQueriesMatchSequential(t *testing.T) {
	ref, refTypes := concurrencyWorld(t)
	want := runQueries(ref, refTypes, 0)
	x, types := concurrencyWorld(t)
	ctx := x.(*isAssignableToTestObj).f_analysisContext.(TestAnalysisContext)
	Freeze(x.TestLibrary())
	Freeze(ctx.CoreLibrary())
	Freeze(ctx.AsyncLibrary())
	const workers = 32
	got := make([]queryResults, workers)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			<-start
			got[w] = runQueries(x, types, 0)
		}(w)
	}
	close(start)
	wg.Wait()
	for w, g := range got {
		if fmt.Sprint(g) != fmt.Sprint(want) {
			t.Fatalf("worker %d differs from the sequential result", w)
		}
	}
}
