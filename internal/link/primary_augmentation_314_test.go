package link

import (
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/features"
	. "github.com/codenameakshay/dartgo/internal/model"
)

func TestPrimaryAugmentationRetainsDeclaringFieldParameter314(t *testing.T) {
	g := projectFromSources(t, map[string]string{"a.dart": `class A({var int n1 = 0}) {}
augment class A { augment A(int p1); }`}, "a.dart")
	for _, cycle := range g.Cycles {
		for _, file := range cycle.Libraries {
			file.Features = features.NewFeatureSet(features.CurrentVersion, []string{"augmentations"})
		}
	}
	res, err := LinkProject(g, parseLink)
	if err != nil {
		t.Fatal(err)
	}
	for uri, lib := range res.Libraries {
		if !strings.HasSuffix(uri, "/a.dart") {
			continue
		}
		constructor := lib.Classes()[0].Constructors()[0]
		for _, parameter := range constructor.FormalParameters() {
			if parameter.Name() == nil || *parameter.Name() != "n1" {
				continue
			}
			fieldParameter, ok := parameter.(FieldFormalParameterElement)
			if !ok || !fieldParameter.IsDeclaring() || fieldParameter.Field() == nil {
				t.Fatalf("declaring parameter lost field: %T", parameter)
			}
			if name := fieldParameter.Field().Name(); name == nil || *name != "n1" {
				t.Fatalf("wrong initialized field: %v", name)
			}
			return
		}
		t.Fatal("missing original named parameter")
	}
	t.Fatal("missing library")
}
