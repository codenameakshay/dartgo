// Command convelide avoids allocating intermediate slices for covariant lists.
//
// Length and nil checks still validate every element. Nested copies validate the
// intermediate type before producing the final copy. Indexing and iteration keep
// the original copy because the index expression or loop body can mutate its source.
//
// usage: go run ./tool/portgen/convelide <dir>...
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
)

func main() {
	status := 0
	for _, dir := range os.Args[1:] {
		files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
		for _, path := range files {
			if err := process(path); err != nil {
				fmt.Fprintln(os.Stderr, "convelide:", err)
				status = 1
			}
		}
	}
	os.Exit(status)
}

func process(path string) error {
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Contains(src, []byte("rtConvSlice[")) {
		return nil
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return err
	}
	r := &rewriter{}
	r.walk(reflect.ValueOf(file))
	if r.n == 0 {
		return nil
	}
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, file); err != nil {
		return err
	}
	out, err := format.Source(buf.Bytes())
	if err != nil {
		return err
	}
	return os.WriteFile(path, out, 0o644)
}

type rewriter struct{ n int }

var (
	exprType = reflect.TypeOf((*ast.Expr)(nil)).Elem()
)

func (r *rewriter) walk(v reflect.Value) {
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return
		}
		if v.Kind() == reflect.Interface && v.Type() == exprType {
			e := v.Interface().(ast.Expr)
			r.walk(v.Elem())
			if ne := r.expr(v.Interface().(ast.Expr)); ne != e {
				v.Set(reflect.ValueOf(ne))
			}
			return
		}
		r.walk(v.Elem())
	case reflect.Struct:
		if v.Type() == reflect.TypeOf(ast.Object{}) || v.Type() == reflect.TypeOf(ast.Scope{}) {
			return
		}
		for i := 0; i < v.NumField(); i++ {
			f := v.Field(i)
			if !f.CanSet() && v.Type().Field(i).PkgPath != "" {
				continue
			}
			switch v.Type().Field(i).Name {
			case "Obj", "Scope", "Unresolved", "Imports", "Comments":
				continue
			}
			r.walk(f)
		}
	case reflect.Slice:
		for i := 0; i < v.Len(); i++ {
			r.walk(v.Index(i))
		}
	}
}

func conv(e ast.Expr) (call *ast.CallExpr, to, from ast.Expr, ok bool) {
	c, isCall := e.(*ast.CallExpr)
	if !isCall || len(c.Args) != 1 || c.Ellipsis != token.NoPos {
		return nil, nil, nil, false
	}
	ix, isIx := c.Fun.(*ast.IndexListExpr)
	if !isIx || len(ix.Indices) != 2 {
		return nil, nil, nil, false
	}
	if id, isId := ix.X.(*ast.Ident); !isId || id.Name != "rtConvSlice" {
		return nil, nil, nil, false
	}
	return c, ix.Indices[0], ix.Indices[1], true
}

func checkSlice(c *ast.CallExpr, to, from ast.Expr) ast.Expr {
	return &ast.CallExpr{
		Fun:  &ast.IndexListExpr{X: ast.NewIdent("rtCheckSlice"), Indices: []ast.Expr{to, from}},
		Args: c.Args,
	}
}

func (r *rewriter) expr(e ast.Expr) ast.Expr {
	switch x := e.(type) {
	case *ast.CallExpr:
		if c, to, _, ok := conv(x); ok {
			if inner, via, from, ok := conv(c.Args[0]); ok {
				r.n++
				return &ast.CallExpr{
					Fun:  &ast.IndexListExpr{X: ast.NewIdent("rtConvSliceVia"), Indices: []ast.Expr{to, via, from}},
					Args: inner.Args,
				}
			}
		}
		if id, ok := x.Fun.(*ast.Ident); ok && id.Name == "len" && id.Obj == nil && len(x.Args) == 1 {
			if c, to, from, ok := conv(x.Args[0]); ok {
				r.n++
				return &ast.CallExpr{Fun: x.Fun, Args: []ast.Expr{checkSlice(c, to, from)}}
			}
		}
	case *ast.BinaryExpr:
		if x.Op == token.EQL || x.Op == token.NEQ {
			if c, to, from, ok := conv(x.X); ok && isNil(x.Y) {
				r.n++
				return &ast.BinaryExpr{X: checkSlice(c, to, from), Op: x.Op, Y: x.Y}
			}
		}
	}
	return e
}

func isNil(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "nil"
}
