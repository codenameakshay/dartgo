package model

import (
	"sync"
	"testing"
)

func TestConcurrentColdAnalysisCaches(t *testing.T) {
	x := NewIsAssignableToTest()
	x.SetUp()
	x.BuildTestLibrary(
		[]ClassSpec{
			NewClassSpec("class C<T>", []ConstructorSpec{NewConstructorSpec("new()")}, nil),
			NewClassSpec("class Enum", nil, nil),
		},
		nil, nil, nil, nil, []string{"dart:core", "dart:async"}, nil, nil,
	)
	ctor := x.ClassElement("C").Constructors()[0].(ConstructorElementImpl)
	ctor.set_returnType(nil)
	ctx := x.(*isAssignableToTestObj).f_analysisContext.(TestAnalysisContext)
	provider := NewTypeProviderImpl(ctx.AsyncLibrary(), x.TestLibrary())
	meta := NewMetadataImpl(nil)
	var workers sync.WaitGroup
	start := make(chan struct{})
	for range 12 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			if got := ctor.ReturnType().GetDisplayString(false, false, true); got != "C<T>" {
				t.Errorf("constructor return type = %s", got)
			}
			if got := provider.EnumType(); got == nil || !rtPtrEq(got.Element().Name(), "Enum") {
				t.Errorf("enum type = %v", got)
			}
			if meta.HasDeprecated() || meta.HasOverride() {
				t.Error("empty metadata returned flags")
			}
		}()
	}
	close(start)
	workers.Wait()
}
