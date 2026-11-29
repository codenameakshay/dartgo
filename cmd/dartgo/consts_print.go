package main

import (
	"slices"
	"strconv"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/constant"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/oracleprint"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/tosource"
)

// constsUnitText is oracle/lib/consts_dump.dart's _ConstCollector over a resolved unit:
// computeConstantValue of every const variable, annotation and default value, in
// source order, printed with the analyzer's DartObjectPrinter.
func constsUnitText(unit *ast.CompilationUnit) string {
	var b strings.Builder
	emit := func(label string, node ast.Node, value model.DartObject) {
		b.WriteString(label + " [" + strconv.Itoa(node.Offset()) + ", " + strconv.Itoa(node.End()) + ")\n")
		sink := oracleprint.NewTreeStringSink("  ", &b)
		sink.WriteIndent()
		p := dartObjectPrinter{sink: sink, ep: oracleprint.NewElementPrinter(oracleprint.NewElementPrinterConfiguration(), sink)}
		if o, ok := value.(constant.CDartObjectImpl); ok && o != nil {
			p.write(o)
		} else {
			sink.Writeln("<null>")
		}
	}
	ast.Walk(unit, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.VariableDeclaration:
			if f := n.DeclaredFragment(); f != nil {
				if e, ok := f.Element().(model.VariableElement); ok && e.IsConst() {
					emit("variable "+n.Name().Lexeme(), n, e.ComputeConstantValue())
				}
			}
		case *ast.Annotation:
			var value model.DartObject
			if a := n.ElementAnnotation(); a != nil {
				value = a.ComputeConstantValue()
			}
			emit("annotation "+tosource.ToSource(n), n, value)
		case *ast.FormalParameterDefaultClause:
			if p, ok := n.Parent().(ast.FormalParameter); ok {
				name := ""
				if t := p.Name(); t != nil {
					name = t.Lexeme()
				}
				var value model.DartObject
				if f := p.DeclaredFragment(); f != nil {
					if e, ok := f.Element().(model.VariableElement); ok {
						value = e.ComputeConstantValue()
					}
				}
				emit("default "+name, n, value)
			}
		}
		return true
	})
	return b.String()
}

// dartObjectPrinter is the analyzer's DartObjectPrinter (oracle/lib/vendor/dart_object_printer.dart)
// with the default configuration.
type dartObjectPrinter struct {
	sink oracleprint.TreeStringSink
	ep   oracleprint.ElementPrinter
}

func (p *dartObjectPrinter) write(o constant.CDartObjectImpl) {
	if o == nil {
		p.sink.Writeln("<null>")
		return
	}
	t := o.Type()
	switch state := o.State().(type) {
	case nil:
	default:
		switch {
		case o.IsUnknown():
			p.sink.Write("<unknown> ")
			p.ep.WriteType(t)
		case t.IsDartCoreBool():
			p.sink.Write("bool ")
			p.sink.Writeln(optBool(o.ToBoolValue()))
		case t.IsDartCoreDouble():
			p.sink.Write("double ")
			if v := o.ToDoubleValue(); v != nil {
				p.sink.Writeln(constant.DoubleToString(*v))
			} else {
				p.sink.Writeln("null")
			}
		case t.IsDartCoreInt():
			p.sink.Write("int ")
			if v := o.ToIntValue(); v != nil {
				p.sink.Writeln(strconv.Itoa(*v))
			} else {
				p.sink.Writeln("null")
			}
		case t.IsDartCoreNull():
			p.sink.Writeln("Null null")
		case t.IsDartCoreString():
			p.sink.Write("String ")
			if v := o.ToStringValue(); v == nil || *v == "" {
				p.sink.Writeln("<empty>")
			} else {
				p.sink.Writeln(*v)
			}
		default:
			p.writeState(t, state, o)
		}
	}
	if inv := o.ConstructorInvocation(); inv != nil {
		p.sink.WithIndent(func() {
			p.sink.WritelnWithIndent("constructorInvocation")
			p.sink.WithIndent(func() {
				p.ep.WriteNamedElement2("constructor", inv.Constructor())
				var positional []any
				for i, a := range inv.PositionalArguments() {
					positional = append(positional, [2]any{i, a})
				}
				p.sink.WriteElements("positionalArguments", positional, func(x any) {
					e := x.([2]any)
					p.sink.WriteWithIndent(strconv.Itoa(e[0].(int)) + ": ")
					p.write(e[1].(constant.CDartObjectImpl))
				})
				var named []any
				for _, e := range inv.NamedArguments().Entries() {
					named = append(named, [2]any{e.Key, e.Value})
				}
				p.sink.WriteElements("namedArguments", named, func(x any) {
					e := x.([2]any)
					p.sink.WriteIndent()
					p.sink.Write(e[0].(string) + ": ")
					p.write(e[1].(constant.CDartObjectImpl))
				})
			})
		})
	}
	if v := o.Variable(); v != nil {
		p.sink.WithIndent(func() { p.ep.WriteNamedElement2("variable", v) })
	}
	if notErased := o.TypeNotExtensionTypeErased(); !notErased.Equal(t) {
		p.sink.WithIndent(func() { p.ep.WriteNamedType("typeNotExtensionTypeErased", notErased) })
	}
}

func (p *dartObjectPrinter) writeState(t model.TypeImpl, state constant.InstanceState, o constant.CDartObjectImpl) {
	switch state := state.(type) {
	case constant.FunctionState:
		p.ep.WriteType(t)
		p.sink.WithIndent(func() { p.ep.WriteNamedElement2("element", state.Element()) })
		p.writeTypeArguments(state.TypeArguments())
	case constant.GenericState:
		p.ep.WriteType(t)
		p.sink.WithIndent(func() {
			fields := state.Fields()
			keys := fields.Keys()
			slices.SortFunc(keys, project.CompareDartStrings)
			for _, k := range keys {
				p.sink.WriteIndent()
				p.sink.Write(k + ": ")
				p.write(fields.Get(k))
			}
		})
	case constant.ListState:
		p.ep.WriteType(t)
		p.writeElements(state.Elements())
	case constant.MapState:
		p.ep.WriteType(t)
		p.sink.WithIndent(func() {
			entries := state.Entries().Entries()
			if len(entries) == 0 {
				return
			}
			p.sink.WritelnWithIndent("entries")
			p.sink.WithIndent(func() {
				for _, e := range entries {
					p.sink.WritelnWithIndent("entry")
					p.sink.WithIndent(func() {
						p.sink.WriteIndent()
						p.sink.Write("key: ")
						p.write(e.Key)
						p.sink.WriteIndent()
						p.sink.Write("value: ")
						p.write(e.Value)
					})
				}
			})
		})
	case constant.RecordState:
		p.sink.Write("Record")
		p.ep.WriteType(t)
		p.sink.WithIndent(func() {
			if positional := state.PositionalFields(); len(positional) > 0 {
				p.sink.WritelnWithIndent("positionalFields")
				p.sink.WithIndent(func() {
					for i, f := range positional {
						p.sink.WriteIndent()
						p.sink.Write("$" + strconv.Itoa(i+1) + ": ")
						p.write(f)
					}
				})
			}
			named := state.NamedFields()
			if named.Len() > 0 {
				p.sink.WritelnWithIndent("namedFields")
				p.sink.WithIndent(func() {
					keys := named.Keys()
					slices.SortFunc(keys, project.CompareDartStrings)
					for _, k := range keys {
						p.sink.WriteIndent()
						p.sink.Write(k + ": ")
						p.write(named.Get(k))
					}
				})
			}
		})
	case constant.SetState:
		p.ep.WriteType(t)
		p.writeElements(state.Elements().Items())
	case constant.TypeState:
		p.ep.WriteType(o.Type())
		p.sink.WithIndent(func() {
			p.ep.WriteNamedType("toTypeValue", nilType(o.ToTypeValue()))
			p.ep.WriteNamedType("toTypeValueNotExtensionTypeErased", nilType(o.ToTypeValueNotExtensionTypeErased()))
		})
	default:
		panic("dartObjectPrinter: unimplemented state")
	}
}

func (p *dartObjectPrinter) writeElements(elements []constant.CDartObjectImpl) {
	p.sink.WithIndent(func() {
		if len(elements) == 0 {
			return
		}
		p.sink.WritelnWithIndent("elements")
		p.sink.WithIndent(func() {
			for _, e := range elements {
				p.sink.WriteIndent()
				p.write(e)
			}
		})
	})
}

func (p *dartObjectPrinter) writeTypeArguments(types []model.TypeImpl) {
	p.sink.WithIndent(func() {
		var list []model.DartType
		if types != nil {
			list = make([]model.DartType, len(types))
			for i, t := range types {
				list[i] = t
			}
		}
		p.ep.WriteTypeList("typeArguments", list)
	})
}

func optBool(b *bool) string {
	if b == nil {
		return "null"
	}
	return strconv.FormatBool(*b)
}

// nilType keeps a missing type a nil interface for the element printer.
func nilType(t model.TypeImpl) model.DartType {
	if t == nil {
		return nil
	}
	return t
}
