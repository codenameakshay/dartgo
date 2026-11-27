package testlistener

import (
	"reflect"
	"strconv"
	"strings"
)

// dartStr is Dart's string interpolation of a value.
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
	case *string:
		if x == nil {
			return "null"
		}
		return *x
	case interface{ String() string }:
		return x.String()
	}
	panic("dartStr: unsupported value")
}

func (this *ParserTestListener) DoPrint(s string) {
	if s != "" {
		this.sb.WriteString(strings.Repeat("  ", this.indent) + s + "\n")
	} else {
		this.sb.WriteString("\n")
	}
}
