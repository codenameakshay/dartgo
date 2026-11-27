// Port of characters.dart.

package scanner

const (
	C_EOF                  = -1
	C_STX                  = 2
	C_BS                   = 8
	C_TAB                  = 9
	C_LF                   = 10
	C_VTAB                 = 11
	C_FF                   = 12
	C_CR                   = 13
	C_SPACE                = 32
	C_BANG                 = 33
	C_DQ                   = 34
	C_HASH                 = 35
	C_DOLLAR               = 36
	C_PERCENT              = 37
	C_AMPERSAND            = 38
	C_SQ                   = 39
	C_OPEN_PAREN           = 40
	C_CLOSE_PAREN          = 41
	C_STAR                 = 42
	C_PLUS                 = 43
	C_COMMA                = 44
	C_MINUS                = 45
	C_PERIOD               = 46
	C_SLASH                = 47
	C_0                    = 48
	C_1                    = 49
	C_2                    = 50
	C_3                    = 51
	C_4                    = 52
	C_5                    = 53
	C_6                    = 54
	C_7                    = 55
	C_8                    = 56
	C_9                    = 57
	C_COLON                = 58
	C_SEMICOLON            = 59
	C_LT                   = 60
	C_EQ                   = 61
	C_GT                   = 62
	C_QUESTION             = 63
	C_AT                   = 64
	C_A                    = 65
	C_B                    = 66
	C_C                    = 67
	C_D                    = 68
	C_E                    = 69
	C_F                    = 70
	C_G                    = 71
	C_H                    = 72
	C_I                    = 73
	C_J                    = 74
	C_K                    = 75
	C_L                    = 76
	C_M                    = 77
	C_N                    = 78
	C_O                    = 79
	C_P                    = 80
	C_Q                    = 81
	C_R                    = 82
	C_S                    = 83
	C_T                    = 84
	C_U                    = 85
	C_V                    = 86
	C_W                    = 87
	C_X                    = 88
	C_Y                    = 89
	C_Z                    = 90
	C_OPEN_SQUARE_BRACKET  = 91
	C_BACKSLASH            = 92
	C_CLOSE_SQUARE_BRACKET = 93
	C_CARET                = 94
	C_UNDERSCORE           = 95
	C_BACKPING             = 96
	C_a                    = 97
	C_b                    = 98
	C_c                    = 99
	C_d                    = 100
	C_e                    = 101
	C_f                    = 102
	C_g                    = 103
	C_h                    = 104
	C_i                    = 105
	C_j                    = 106
	C_k                    = 107
	C_l                    = 108
	C_m                    = 109
	C_n                    = 110
	C_o                    = 111
	C_p                    = 112
	C_q                    = 113
	C_r                    = 114
	C_s                    = 115
	C_t                    = 116
	C_u                    = 117
	C_v                    = 118
	C_w                    = 119
	C_x                    = 120
	C_y                    = 121
	C_z                    = 122
	C_OPEN_CURLY_BRACKET   = 123
	C_BAR                  = 124
	C_CLOSE_CURLY_BRACKET  = 125
	C_TILDE                = 126
	C_DEL                  = 127
	C_NBSP                 = 160
	C_LS                   = 0x2028
	C_PS                   = 0x2029
	C_FIRST_SURROGATE      = 0xd800
	C_LAST_SURROGATE       = 0xdfff
	C_LAST_CODE_POINT      = 0x10ffff
)

func isDigit(characterCode int) bool {
	return C_0 <= characterCode && characterCode <= C_9
}

func isHexDigit(characterCode int) bool {
	if characterCode <= C_9 {
		return C_0 <= characterCode
	}
	characterCode |= C_a ^ C_A
	return C_a <= characterCode && characterCode <= C_f
}

func hexDigitValue(hexDigit int) int {
	if hexDigit <= C_9 {
		return hexDigit - C_0
	}
	return (hexDigit | (C_a ^ C_A)) - (C_a - 10)
}
