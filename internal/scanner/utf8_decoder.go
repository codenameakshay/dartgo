package scanner

// decodeMalformedUtf8 mirrors Dart's utf8.decode(bytes, allowMalformed: true):
// the DFA in sdk/lib/convert/utf.dart, including its BOM stripping and its
// replacement-character counts.

const (
	utf8IA = 0x00
	utf8BB = 0x10
	utf8AB = 0x20
	utf8X1 = 0x30
	utf8X2 = 0x3A
	utf8X3 = 0x44
	utf8TO = 0x4E
	utf8TS = 0x58
	utf8QO = 0x62
	utf8QR = 0x6C
	utf8B1 = 0x76
	utf8B2 = 0x80
	utf8E1 = 0x41
	utf8E2 = 0x43
	utf8E3 = 0x45
	utf8E4 = 0x47
	utf8E5 = 0x49
	utf8E6 = 0x4B
)

// Types of bytes 0x80-0xFF, as the low five bits of the Dart type letters.
const utf8TypeTable = "" +
	"FFFFFFFFFFFFFFFFGGGGGGGGGGGGGGGG" +
	"HHHHHHHHHHHHHHHHHHHHHHHHHHHIHHHJ" +
	"EEBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB" +
	"KCCCCCCCCCCCCDCLONNNMEEEEEEEEEEE"

var utf8Transitions = func() []byte {
	t := []byte{utf8AB}
	add := func(states ...byte) { t = append(t, states...) }
	add(utf8IA, utf8X1, utf8X2, utf8TS, utf8E3, utf8E2, utf8E2, utf8E2, utf8E2, utf8E2, utf8TO, utf8X2, utf8QR, utf8X3, utf8QO, utf8AB)
	add(utf8IA, utf8X1, utf8X2, utf8TS, utf8E3, utf8E2, utf8E2, utf8E2, utf8E2, utf8E2, utf8TO, utf8B1, utf8QR, utf8X3, utf8QO, utf8AB)
	add(utf8IA, utf8X1, utf8X2, utf8TS, utf8E3, utf8E2, utf8E2, utf8E2, utf8E2, utf8E2, utf8TO, utf8X2, utf8QR, utf8X3, utf8QO, utf8AB)
	add(utf8E1, utf8E1, utf8E1, utf8E1, utf8E1, utf8IA, utf8IA, utf8IA, utf8IA, utf8IA)
	add(utf8E1, utf8E1, utf8E1, utf8E1, utf8E1, utf8X1, utf8X1, utf8X1, utf8X1, utf8X1)
	add(utf8E1, utf8E1, utf8E1, utf8E1, utf8E1, utf8X2, utf8X2, utf8X2, utf8X2, utf8X2)
	add(utf8E1, utf8E1, utf8E1, utf8E1, utf8E1, utf8E4, utf8E4, utf8X1, utf8X1, utf8X1)
	add(utf8E1, utf8E1, utf8E1, utf8E1, utf8E1, utf8X1, utf8X1, utf8E6, utf8E6, utf8E6)
	add(utf8E1, utf8E1, utf8E1, utf8E1, utf8E1, utf8E4, utf8X2, utf8X2, utf8X2, utf8X2)
	add(utf8E1, utf8E1, utf8E1, utf8E1, utf8E1, utf8X2, utf8E5, utf8E5, utf8E5, utf8E5)
	add(utf8E1, utf8E1, utf8E1, utf8E1, utf8E1, utf8X1, utf8X1, utf8X1, utf8B2, utf8X1)
	add(utf8E1, utf8E1, utf8E1, utf8E1, utf8E1, utf8IA, utf8IA, utf8IA, utf8IA, utf8AB, utf8E1, utf8E1, utf8E1, utf8E1, utf8E1)
	return t
}()

func decodeMalformedUtf8(b string) []rune {
	var out []rune
	state := utf8BB
	char := 0
	for i := 0; i < len(b); {
		c := int(b[i])
		i++
		typ := 1
		if c >= 0x80 {
			typ = int(utf8TypeTable[c-0x80]) & 0x1F
		}
		if state <= utf8AB {
			char = c & (0xF0FE >> typ)
		} else {
			char = (c & 0x3F) | (char << 6)
		}
		state = int(utf8Transitions[state+typ])
		if state == utf8IA {
			out = append(out, rune(char))
		} else if state&1 != 0 {
			switch state {
			case utf8E3, utf8E2:
				out = append(out, unicodeReplacementCharacter)
			case utf8E1:
				out = append(out, unicodeReplacementCharacter)
				i--
			default:
				out = append(out, unicodeReplacementCharacter, unicodeReplacementCharacter)
			}
			state = utf8IA
		}
	}
	if state > utf8AB {
		out = append(out, unicodeReplacementCharacter)
	}
	return out
}
