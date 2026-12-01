// Integer literal parsing mirrors IntegerLiteralImpl in analyzer's ast.dart.
package constant

import (
	"math"
	"math/big"
	"strings"

	. "github.com/codenameakshay/dartgo/internal/model"
)

func integerLexeme(node IntegerLiteral) (*big.Int, bool) {
	text := strings.ReplaceAll(node.Literal().Lexeme(), "_", "")
	base := 10
	if strings.HasPrefix(text, "0x") || strings.HasPrefix(text, "0X") {
		base, text = 16, text[2:]
	}
	value, ok := new(big.Int).SetString(text, base)
	return value, ok && value.Sign() >= 0
}

func parseIntegerInt(node IntegerLiteral, negated bool) *int {
	value, ok := integerLexeme(node)
	if !ok {
		return nil
	}
	if negated {
		value.Neg(value)
	}
	// Dart permits unsigned 64-bit hexadecimal literals, interpreted as signed.
	text := strings.ReplaceAll(node.Literal().Lexeme(), "_", "")
	if strings.HasPrefix(strings.ToLower(text), "0x") && value.Sign() >= 0 && value.BitLen() <= 64 {
		result := int(value.Uint64())
		return &result
	}
	if !value.IsInt64() {
		return nil
	}
	result := int(value.Int64())
	return &result
}

func parseIntegerDouble(node IntegerLiteral, negated bool) *float64 {
	value, ok := integerLexeme(node)
	if !ok {
		return nil
	}
	f, accuracy := new(big.Float).SetInt(value).Float64()
	if accuracy != big.Exact || math.IsInf(f, 0) {
		return nil
	}
	if negated {
		f = -f
	}
	return &f
}

func checkArgumentType(typeSystem TypeSystemImpl, value CDartObjectImpl, parameterType TypeImpl, target ASTAstNode) CInvalidConstant {
	if value.IsInvalid() || RuntimeExtensions_runtimeTypeMatch(typeSystem, value, parameterType) {
		return nil
	}
	expression, _ := target.(ASTExpression)
	if named, ok := target.(NamedArgument); ok {
		expression = named.ArgumentExpression()
	}
	runtimeException := expression != nil && typeSystem.IsAssignableTo(ExpressionExtension_typeOrThrow(expression), parameterType, false)
	return NewInvalidConstant_forEntity(false, target, runtimeException, false,
		ConstConstructorParamTypeMismatch.WithArguments()(parameterType.GetDisplayString(false, false, true), value.Type().GetDisplayString(false, false, true)))
}

func stackTraceMessages(message *DiagnosticMessageImpl) []DiagnosticMessage {
	if message == nil {
		return nil
	}
	return []DiagnosticMessage{*message}
}
