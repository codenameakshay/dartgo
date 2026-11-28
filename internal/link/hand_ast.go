//go:build wip

package link

import (
	"reflect"

	"github.com/codenameakshay/dartgo/internal/ast"
)

type astVisitor interface {
	visitNode(n ast.Node)
}

func isNilNode(x any) bool {
	if x == nil {
		return true
	}
	v := reflect.ValueOf(x)
	return v.Kind() == reflect.Pointer && v.IsNil()
}

func acceptNode(v astVisitor, x any) {
	if isNilNode(x) {
		return
	}
	switch t := x.(type) {
	case ast.NodeSequence:
		for _, n := range t.Nodes() {
			v.visitNode(n)
		}
	case ast.Node:
		v.visitNode(t)
	}
}

type NodeList[T ast.Node] = *ast.NodeList[T]

type NodeListImpl[T ast.Node] = *ast.NodeList[T]
