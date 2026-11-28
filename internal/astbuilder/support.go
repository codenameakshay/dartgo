package astbuilder

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/codenameakshay/dartgo/internal/parser"
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// NullValue is the typed null the parser stack holds in place of nil.
type NullValue struct {
	T string
}

func NewNullValue(t string) *NullValue { return &NullValue{T: t} }

func (v *NullValue) String() string { return "NullValue<" + v.T + ">" }

// ParserRecovery marks a stack entry the parser could not recover.
type ParserRecovery struct {
	charOffset int
}

func NewParserRecovery(charOffset int) *ParserRecovery { return &ParserRecovery{charOffset} }

func (r *ParserRecovery) CharOffset() int { return r.charOffset }

func (r *ParserRecovery) String() string {
	return "ParserRecovery(@" + strconv.Itoa(r.charOffset) + ")"
}

func ptr[T any](v T) *T { return &v }

func strp(s string) *string { return &s }

func strEq(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func ptrEq[T comparable](a *T, b T) bool { return a != nil && *a == b }

func boolOr(a, b bool) bool  { return a || b }
func boolAnd(a, b bool) bool { return a && b }
func boolXor(a, b bool) bool { return a != b }

func nonNull[T any](v T) T {
	if reflect.ValueOf(&v).Elem().IsZero() {
		panic("null check operator used on a null value")
	}
	return v
}

// nilSafe converts a possibly nil pointer to an interface without making a non-nil interface of a nil pointer.
func nilSafe[T any](v any) T {
	var zero T
	if v == nil {
		return zero
	}
	if rv := reflect.ValueOf(v); rv.Kind() == reflect.Pointer && rv.IsNil() {
		return zero
	}
	return v.(T)
}

func dartStr(v any) string {
	if v == nil {
		return "null"
	}
	if rv := reflect.ValueOf(v); rv.Kind() == reflect.Pointer && rv.IsNil() {
		return "null"
	}
	switch x := v.(type) {
	case string:
		return x
	case int:
		return strconv.Itoa(x)
	case bool:
		return strconv.FormatBool(x)
	case interface{ String() string }:
		return x.String()
	}
	return fmt.Sprint(v)
}

func dartTypeName(v any) string { return reflect.TypeOf(v).Elem().Name() }

// cast is Dart's `as` for a non-nullable type.
func cast[T any](v any) T {
	r, ok := v.(T)
	if !ok {
		panic(fmt.Sprintf("type '%T' is not a subtype of type '%T'", v, *new(T)))
	}
	return r
}

// castNil is Dart's `as` for a nullable type.
func castNil[T any](v any) T {
	var zero T
	if v == nil {
		return zero
	}
	if rv := reflect.ValueOf(v); rv.Kind() == reflect.Pointer && rv.IsNil() {
		return zero
	}
	return cast[T](v)
}

// castSlice is Dart's `as List<T>`: lists are covariant, Go slices are not.
func castSlice[T any](v any) []T {
	if r, ok := v.([]T); ok {
		return r
	}
	rv := reflect.ValueOf(v)
	if v == nil || rv.Kind() != reflect.Slice {
		panic(fmt.Sprintf("type '%T' is not a subtype of type '[]%T'", v, *new(T)))
	}
	out := make([]T, rv.Len())
	for i := range out {
		out[i] = cast[T](rv.Index(i).Interface())
	}
	return out
}

func castSliceNil[T any](v any) []T {
	if v == nil {
		return nil
	}
	return castSlice[T](v)
}

func dartJoin[T any](list []T, sep string) string {
	var b strings.Builder
	for i, v := range list {
		if i > 0 {
			b.WriteString(sep)
		}
		b.WriteString(dartStr(v))
	}
	return b.String()
}

// internalProblem is the Dart front end's internalProblem: it throws.
func internalProblem(message *diag.Message, charOffset int, uri string) {
	panic(message.String())
}

func setAdd[K comparable](m map[K]struct{}, k K) bool {
	if _, ok := m[k]; ok {
		return false
	}
	m[k] = struct{}{}
	return true
}

func firstOrNull[T any](l []T) T {
	var zero T
	if len(l) == 0 {
		return zero
	}
	return l[0]
}

func lastOrNull[T any](l []T) T {
	var zero T
	if len(l) == 0 {
		return zero
	}
	return l[len(l)-1]
}

func singleOrNull[T any](l []T) T {
	var zero T
	if len(l) != 1 {
		return zero
	}
	return l[0]
}

func flatten[T any](l [][]T) []T {
	var out []T
	for _, x := range l {
		out = append(out, x...)
	}
	return out
}

func nonNulls[T any](l []T) []T {
	var out []T
	for _, x := range l {
		if !isNil(x) {
			out = append(out, x)
		}
	}
	return out
}

func isNil(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	return rv.Kind() == reflect.Pointer && rv.IsNil()
}

func reversed[T any](l []T) []T {
	out := make([]T, len(l))
	for i, x := range l {
		out[len(l)-1-i] = x
	}
	return out
}

func concat[T any](parts ...[]T) []T {
	var out []T
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func dartInsert[T any](l []T, index int, v T) []T {
	l = append(l, v)
	copy(l[index+1:], l[index:])
	l[index] = v
	return l
}

func uriIsScheme(uri, scheme string) bool { return strings.HasPrefix(uri, scheme+":") }

func dartDoubleParse(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		panic("FormatException: " + s)
	}
	return f
}

// The tokens Tokens (ast_binary_tokens.dart) makes: unattached, at offset -1.
func TokensSemicolon() *scanner.Token {
	return scanner.NewToken(scanner.TokenTypeSemicolon, -1, nil)
}

func TokensOpenCurlyBracket() *scanner.Token {
	return scanner.NewToken(scanner.TokenTypeOpenCurlyBracket, -1, nil)
}

func TokensCloseCurlyBracket() *scanner.Token {
	return scanner.NewToken(scanner.TokenTypeCloseCurlyBracket, -1, nil)
}

func dartFilled[T any](n int, v T, _ ...bool) []T {
	out := make([]T, n)
	for i := range out {
		out[i] = v
	}
	return out
}

func pseudoCode(c *diag.Code) diag.PseudoSharedCode {
	if p, ok := c.PseudoSharedCode(); ok {
		return p
	}
	return -1
}

// intFromToken is Dart's intFromToken: nil where the literal does not fit an int.
func intFromToken(token *scanner.Token, hasSeparators bool) *int {
	v := parser.IntFromToken(token, hasSeparators)
	if v == nil {
		return nil
	}
	i := int(*v)
	return &i
}

func doubleFromToken(token *scanner.Token, hasSeparators bool) float64 {
	v, err := parser.DoubleFromToken(token, hasSeparators)
	if err != nil {
		panic("FormatException: " + err.Error())
	}
	return v
}

// isList is Dart's `is List`: any slice, whatever its element type.
func isList(v any) bool {
	return v != nil && reflect.TypeOf(v).Kind() == reflect.Slice
}

// anyList is the List<Object> view of a list; adding to it does not change the original.
func anyList(v any) []any {
	rv := reflect.ValueOf(v)
	out := make([]any, rv.Len())
	for i := range out {
		out[i] = rv.Index(i).Interface()
	}
	return out
}

func dartRemoveLast[T any](l *[]T) T {
	v := (*l)[len(*l)-1]
	*l = (*l)[:len(*l)-1]
	return v
}

func dartRemoveAt[T any](l *[]T, i int) T {
	v := (*l)[i]
	*l = append((*l)[:i], (*l)[i+1:]...)
	return v
}
