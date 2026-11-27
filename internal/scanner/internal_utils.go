// Port of internal_utils.dart.

package scanner

func isIdentifierChar(next int, allowDollar bool) bool {
	return (C_a <= next && next <= C_z) ||
		(C_A <= next && next <= C_Z) ||
		(C_0 <= next && next <= C_9) ||
		next == C_UNDERSCORE ||
		(next == C_DOLLAR && allowDollar)
}

func isIdentifierCharAllowDollarTableLookup(next int) bool {
	return isIdentifierChar(next, true)
}
