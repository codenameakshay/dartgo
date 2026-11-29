package project

import (
	"errors"
	"reflect"
	"testing"
)

func TestYAMLSourceSpans(t *testing.T) {
	const content = "a: \r\n😀: ['é', x  ]\r\nz:\n"
	n, err := ParseYAMLNode(content)
	if err != nil {
		t.Fatal(err)
	}
	list := n.ValueAt("😀")
	for name, check := range map[string]struct {
		node           *Node
		offset, length int
	}{
		"plain key":    {n.KeyAt("😀"), 5, 2},
		"quoted value": {list.List[0], 10, 3},
		"plain value":  {list.List[1], 15, 1},
		"flow list":    {list, 9, 10},
		"empty value":  {n.ValueAt("z"), 22, 0},
	} {
		if check.node.Offset() != check.offset || check.node.Length() != check.length {
			t.Errorf("%s: got %d+%d, want %d+%d", name, check.node.Offset(), check.node.Length(), check.offset, check.length)
		}
	}
	if got := YAMLLineStarts(content); !reflect.DeepEqual(got, []int{0, 5, 21, 24}) {
		t.Errorf("line starts %v", got)
	}
}

func TestYAMLDuplicateKeySourceSpan(t *testing.T) {
	_, err := ParseYAMLNode("a: 1\n'a': 2\n")
	var syntax *yamlSyntaxError
	if !errors.As(err, &syntax) || syntax.start.offset != 5 || syntax.end != 8 ||
		syntax.msg != "Duplicate mapping key." {
		t.Fatalf("wrong error span or message: %#v (%v)", syntax, err)
	}
}
