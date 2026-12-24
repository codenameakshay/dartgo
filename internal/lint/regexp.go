package lint

import (
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf16"

	"github.com/codenameakshay/dartgo/internal/ast"
)

func registerRegexp() {
	defineNode(codeValidRegexps, func(c *context, n *ast.InstanceCreationExpression) {
		ctor := n.ConstructorName().Element()
		if ctor == nil || !elementIs(ctor.EnclosingElement(), "RegExp", "dart:core") {
			return
		}
		args := n.ArgumentList().Arguments()
		first, ok := args.FirstOrNull().(ast.StringLiteral)
		if !ok || first.StringValue() == nil {
			return
		}
		u := false
		for _, a := range args.Slice() {
			if a, ok := a.(*ast.NamedArgument); ok && a.Name().Lexeme() == "unicode" {
				b, literal := a.ArgumentExpression().(*ast.BooleanLiteral)
				if literal && b.Value() {
					u = true
					break
				}
			}
		}
		if !validECMARegexp(*first.StringValue(), u) {
			c.report(codeValidRegexps, first)
		}
	})
}

// Dart's RegExp follows ECMAScript, including lookarounds, backreferences and
// the legacy (non-Unicode) grammar. RE2 does not recognize that language.
type ecmaRegexp struct {
	text    []rune
	i       int
	unicode bool
	total   int
	named   bool
	names   map[string][][]regexpBranch
	refs    []string
	branch  []regexpBranch
	nextID  int
}

type regexpBranch struct{ id, alternative int }

func validECMARegexp(s string, u bool) bool {
	p := ecmaRegexp{text: []rune(s), unicode: u, names: map[string][][]regexpBranch{}}
	if !u {
		units := utf16.Encode(p.text)
		p.text = make([]rune, len(units))
		for i, unit := range units {
			p.text[i] = rune(unit)
		}
	}
	for i, class := 0, false; i < len(p.text); i++ {
		switch p.text[i] {
		case '\\':
			i++
		case '[':
			class = true
		case ']':
			class = false
		case '(':
			if !class {
				if i+1 == len(p.text) || p.text[i+1] != '?' {
					p.total++
				} else if i+3 < len(p.text) && p.text[i+2] == '<' && p.text[i+3] != '=' && p.text[i+3] != '!' {
					p.total++
					p.named = true
				}
			}
		}
	}
	if !p.disjunction() || p.i != len(p.text) {
		return false
	}
	for _, name := range p.refs {
		if len(p.names[name]) == 0 {
			return false
		}
	}
	return true
}

const regexEOF rune = -1

func (p *ecmaRegexp) peek() rune {
	if p.i == len(p.text) {
		return regexEOF
	}
	return p.text[p.i]
}

func (p *ecmaRegexp) next() rune {
	r := p.peek()
	if r != regexEOF {
		p.i++
	}
	return r
}

func (p *ecmaRegexp) eat(want rune) bool {
	if p.peek() != want {
		return false
	}
	p.i++
	return true
}

func (p *ecmaRegexp) disjunction() bool {
	p.nextID++
	level := len(p.branch)
	p.branch = append(p.branch, regexpBranch{id: p.nextID})
	defer func() { p.branch = p.branch[:level] }()
	for {
		switch p.peek() {
		case regexEOF, ')':
			return true
		case '|':
			p.i++
			p.branch[level].alternative++
		default:
			if !p.term() {
				return false
			}
		}
	}
}

func (p *ecmaRegexp) term() bool {
	start := p.i
	atom, valid := true, true
	switch r := p.next(); r {
	case '*', '+', '?':
		return false
	case '^', '$':
		atom = false
	case '[', '(':
		if r == '[' {
			valid = p.class()
		} else {
			atom, valid = p.group()
		}
	case '\\':
		if p.eat('b') || p.eat('B') {
			atom = false
		} else {
			_, valid = p.escape(false)
		}
	case '{':
		p.i = start
		if exists, _ := p.interval(); exists || p.unicode {
			return false
		}
		p.i++
	case '}', ']':
		valid = !p.unicode
	}
	if !valid {
		return false
	}
	if p.eat('*') || p.eat('+') || p.eat('?') {
		p.eat('?')
		return atom
	}
	if exists, ordered := p.interval(); exists {
		p.eat('?')
		return atom && ordered
	}
	return true
}

func (p *ecmaRegexp) group() (atom, valid bool) {
	atom = true
	if p.eat('?') {
		switch p.next() {
		case ':':
		case '=', '!':
			atom = !p.unicode
		case '<':
			if p.eat('=') || p.eat('!') {
				atom = false
			} else {
				name, ok := p.groupName()
				if !ok || !p.recordGroupName(name) {
					return false, false
				}
			}
		case 'i', 'm', 's', '-':
			p.i--
			if !p.modifiers() {
				return false, false
			}
		default:
			return false, false
		}
	}
	return atom, p.disjunction() && p.eat(')')
}

func (p *ecmaRegexp) recordGroupName(name string) bool {
	for _, earlier := range p.names[name] {
		disjoint := false
		for i := 0; i < min(len(earlier), len(p.branch)); i++ {
			if earlier[i].id != p.branch[i].id {
				break
			}
			if earlier[i].alternative != p.branch[i].alternative {
				disjoint = true
				break
			}
		}
		if !disjoint {
			return false
		}
	}
	p.names[name] = append(p.names[name], slices.Clone(p.branch))
	return true
}

func (p *ecmaRegexp) modifiers() bool {
	var seen uint8
	readFlags := func() (any, valid bool) {
		for flag := strings.IndexRune("ims", p.peek()); flag >= 0; flag = strings.IndexRune("ims", p.peek()) {
			bit := uint8(1 << flag)
			if seen&bit != 0 {
				return false, false
			}
			seen |= bit
			p.i++
			any = true
		}
		return any, true
	}
	positive, valid := readFlags()
	if !valid {
		return false
	}
	if p.eat('-') {
		negative, valid := readFlags()
		return negative && valid && p.eat(':')
	}
	return positive && p.eat(':')
}

func (p *ecmaRegexp) groupName() (string, bool) {
	var name []rune
	for !p.eat('>') {
		r := p.next()
		if r == '\\' {
			if !p.eat('u') {
				return "", false
			}
			var ok bool
			r, ok = p.unicodeEscape(true)
			if !ok {
				return "", false
			}
		} else if 0xd800 <= r && r <= 0xdbff && 0xdc00 <= p.peek() && p.peek() <= 0xdfff {
			r = utf16.DecodeRune(r, p.next())
		}
		if r != '$' && r != '_' && !inRegexpRanges(r, regexpIDStart) &&
			(len(name) == 0 || !inRegexpRanges(r, regexpIDContinueOnly) && r != '\u200c' && r != '\u200d') {
			return "", false
		}
		name = append(name, r)
	}
	return string(name), len(name) != 0
}

// Each pair of boundaries is a half-open range from the SDK's Unicode tables.
func inRegexpRanges(r rune, boundaries []rune) bool {
	return sort.Search(len(boundaries), func(i int) bool { return boundaries[i] > r })%2 != 0
}

func (p *ecmaRegexp) interval() (exists, ordered bool) {
	start := p.i
	if !p.eat('{') {
		return false, false
	}
	a := p.decimals()
	if a == "" {
		p.i = start
		return false, false
	}
	if p.eat(',') {
		b := p.decimals()
		ordered = true
		if b != "" {
			// The Dart VM saturates both bounds at the largest signed 32-bit value.
			lo, _ := strconv.ParseInt(a, 10, 32)
			hi, _ := strconv.ParseInt(b, 10, 32)
			ordered = lo <= hi
		}
	} else {
		ordered = true
	}
	if !p.eat('}') {
		p.i = start
		return false, false
	}
	return true, ordered
}

func (p *ecmaRegexp) decimals() string {
	start := p.i
	for isDecimal(p.peek()) {
		p.i++
	}
	return string(p.text[start:p.i])
}

func isDecimal(r rune) bool { return '0' <= r && r <= '9' }

const regexpClassSet rune = -2

func (p *ecmaRegexp) class() bool {
	p.eat('^')
	for !p.eat(']') {
		l, ok := p.classAtom()
		if !ok {
			return false
		}
		if p.peek() == '-' && p.i+1 < len(p.text) && p.text[p.i+1] != ']' {
			p.i++
			r, ok := p.classAtom()
			if !ok || ((l == regexpClassSet || r == regexpClassSet) && p.unicode) ||
				l >= 0 && r >= 0 && r < l {
				return false
			}
		}
	}
	return true
}

func (p *ecmaRegexp) classAtom() (rune, bool) {
	r := p.next()
	if r == '\\' {
		return p.escape(true)
	}
	return r, r != regexEOF
}

func (p *ecmaRegexp) escape(inClass bool) (rune, bool) {
	start := p.i
	r := p.next()
	switch r {
	case regexEOF:
		return 0, false
	case 'd', 'D', 's', 'S', 'w', 'W':
		return regexpClassSet, true
	case 'p', 'P':
		if p.unicode {
			return regexpClassSet, p.property()
		}
	case 'f':
		return '\f', true
	case 'n':
		return '\n', true
	case 'r':
		return '\r', true
	case 't':
		return '\t', true
	case 'v':
		return '\v', true
	case 'b':
		return '\b', true
	case 'c':
		if n := p.peek(); 'A' <= n && n <= 'Z' || 'a' <= n && n <= 'z' ||
			inClass && !p.unicode && (isDecimal(n) || n == '_') {
			p.i++
			return n % 32, true
		}
		if !p.unicode {
			p.i--
			return '\\', true
		}
	case 'x':
		if x, ok := p.hex(2); ok {
			return x, true
		}
	case 'u':
		if x, ok := p.unicodeEscape(p.unicode); ok {
			return x, true
		}
	case 'k':
		if p.unicode || p.named {
			if inClass || !p.eat('<') {
				return 0, false
			}
			if name, ok := p.groupName(); ok {
				p.refs = append(p.refs, name)
				return 0, true
			}
			return 0, false
		}
	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		if r == '0' && !isDecimal(p.peek()) {
			return 0, true
		}
		if !inClass && r != '0' {
			p.i = start
			s := p.decimals()
			if n, err := strconv.Atoi(s); err == nil && n <= p.total {
				return 0, true
			}
		}
		if p.unicode {
			return 0, false
		}
		p.i = start + 1
		if '0' <= r && r <= '7' {
			value := r - '0'
			for i := 0; i < 2 && value <= 31; i++ {
				n := p.peek()
				if n < '0' || n > '7' {
					break
				}
				p.i++
				value = value*8 + n - '0'
			}
			return value, true
		}
		return r, true
	}
	return r, !p.unicode || strings.ContainsRune("^$\\.*+?()[]{}|/", r) || inClass && r == '-'
}

func (p *ecmaRegexp) unicodeEscape(braces bool) (rune, bool) {
	start := p.i
	if braces && p.eat('{') {
		r := rune(0)
		digits := p.i
		for {
			d := hexValue(p.peek())
			if d < 0 {
				break
			}
			p.i++
			r = r*16 + d
			if r > unicode.MaxRune {
				p.i = start
				return 0, false
			}
		}
		if p.i > digits && p.eat('}') {
			return r, true
		}
		p.i = start
		return 0, false
	}
	r, ok := p.hex(4)
	if ok && braces && 0xd800 <= r && r <= 0xdbff {
		end := p.i
		if p.eat('\\') && p.eat('u') {
			if low, ok := p.hex(4); ok && 0xdc00 <= low && low <= 0xdfff {
				return utf16.DecodeRune(r, low), true
			}
		}
		p.i = end
	}
	return r, ok
}

func (p *ecmaRegexp) hex(n int) (rune, bool) {
	start := p.i
	var r rune
	for range n {
		if v := hexValue(p.next()); v >= 0 {
			r = 16*r + v
		} else {
			p.i = start
			return 0, false
		}
	}
	return r, true
}

func hexValue(r rune) rune {
	switch {
	case '0' <= r && r <= '9':
		return r - '0'
	case 'a' <= r && r <= 'f':
		return r - 'a' + 10
	case 'A' <= r && r <= 'F':
		return r - 'A' + 10
	}
	return -1
}

func (p *ecmaRegexp) property() bool {
	if !p.eat('{') {
		return false
	}
	start := p.i
	for p.peek() != '}' && p.peek() != regexEOF {
		p.i++
	}
	value := string(p.text[start:p.i])
	if value == "" || !p.eat('}') {
		return false
	}
	key, v, hasKey := strings.Cut(value, "=")
	if !hasKey {
		return isUnicodeCategory(key) || unicodeBinaryProperties()[key]
	}
	switch key {
	case "General_Category", "gc":
		return isUnicodeCategory(v)
	case "Script", "sc", "Script_Extensions", "scx":
		return regexpScripts()[v]
	}
	return false
}

func isUnicodeCategory(s string) bool {
	return s == "Cn" || unicode.Categories[s] != nil || unicodeCategoryAliases()[s]
}

func namesSet(names string) map[string]bool {
	return maps.Collect(func(yield func(string, bool) bool) {
		for _, name := range strings.Fields(names) {
			if !yield(name, true) {
				return
			}
		}
	})
}

var unicodeCategoryAliases = sync.OnceValue(func() map[string]bool {
	return namesSet("Other Control cntrl Format Unassigned Private_Use Surrogate Letter Cased_Letter LC Lowercase_Letter Modifier_Letter Other_Letter Titlecase_Letter Uppercase_Letter Mark Combining_Mark Spacing_Mark Enclosing_Mark Nonspacing_Mark Number Decimal_Number digit Letter_Number Other_Number Punctuation punct Connector_Punctuation Dash_Punctuation Close_Punctuation Final_Punctuation Initial_Punctuation Other_Punctuation Open_Punctuation Symbol Currency_Symbol Modifier_Symbol Math_Symbol Other_Symbol Separator Line_Separator Paragraph_Separator Space_Separator")
})
var unicodeBinaryProperties = sync.OnceValue(func() map[string]bool {
	return namesSet("ASCII ASCII_Hex_Digit AHex Alphabetic Alpha Any Assigned Bidi_Control Bidi_C Bidi_Mirrored Bidi_M Case_Ignorable CI Cased Changes_When_Casefolded CWCF Changes_When_Casemapped CWCM Changes_When_Lowercased CWL Changes_When_NFKC_Casefolded CWKCF Changes_When_Titlecased CWT Changes_When_Uppercased CWU Dash Default_Ignorable_Code_Point DI Deprecated Dep Diacritic Dia Emoji Emoji_Component EComp Emoji_Modifier EMod Emoji_Modifier_Base EBase Emoji_Presentation EPres Extended_Pictographic ExtPict Extender Ext Grapheme_Base Gr_Base Grapheme_Extend Gr_Ext Hex_Digit Hex ID_Continue IDC ID_Start IDS Ideographic Ideo IDS_Binary_Operator IDSB IDS_Trinary_Operator IDST Join_Control Join_C Logical_Order_Exception LOE Lowercase Lower Math Noncharacter_Code_Point NChar Pattern_Syntax Pat_Syn Pattern_White_Space Pat_WS Quotation_Mark QMark Radical Regional_Indicator RI Sentence_Terminal STerm Soft_Dotted SD Terminal_Punctuation Term Unified_Ideograph UIdeo Uppercase Upper Variation_Selector VS White_Space space XID_Continue XIDC XID_Start XIDS")
})

// Script values and aliases accepted by the Dart 3.13.7 RegExp engine.
// The host Go Unicode tables can include scripts from a different revision.
var regexpScripts = sync.OnceValue(func() map[string]bool {
	return namesSet(`
Adlam Adlm Aghb Ahom Anatolian_Hieroglyphs Arab Arabic Armenian Armi Armn Avestan Avst Bali Balinese
Bamu Bamum Bass Bassa_Vah Batak Batk Beng Bengali Bhaiksuki Bhks Bopo Bopomofo Brah Brahmi Brai
Braille Bugi Buginese Buhd Buhid Cakm Canadian_Aboriginal Cans Cari Carian Caucasian_Albanian Chakma
Cham Cher Cherokee Chorasmian Chrs Common Copt Coptic Cpmn Cprt Cuneiform Cypriot Cypro_Minoan
Cyrillic Cyrl Deseret Deva Devanagari Diak Dives_Akuru Dogr Dogra Dsrt Dupl Duployan Egyp
Egyptian_Hieroglyphs Elba Elbasan Elym Elymaic Ethi Ethiopic Gara Garay Geor Georgian Glag
Glagolitic Gong Gonm Goth Gothic Gran Grantha Greek Grek Gujarati Gujr Gukh Gunjala_Gondi Gurmukhi
Guru Gurung_Khema Han Hang Hangul Hani Hanifi_Rohingya Hano Hanunoo Hatr Hatran Hebr Hebrew Hira
Hiragana Hluw Hmng Hmnp Hung Imperial_Aramaic Inherited Inscriptional_Pahlavi Inscriptional_Parthian
Ital Java Javanese Kaithi Kali Kana Kannada Katakana Kawi Kayah_Li Khar Kharoshthi
Khitan_Small_Script Khmer Khmr Khoj Khojki Khudawadi Kirat_Rai Kits Knda Krai Kthi Lana Lao Laoo
Latin Latn Lepc Lepcha Limb Limbu Lina Linb Linear_A Linear_B Lisu Lyci Lycian Lydi Lydian Mahajani
Mahj Maka Makasar Malayalam Mand Mandaic Mani Manichaean Marc Marchen Masaram_Gondi Medefaidrin Medf
Meetei_Mayek Mend Mende_Kikakui Merc Mero Meroitic_Cursive Meroitic_Hieroglyphs Miao Mlym Modi Mong
Mongolian Mro Mroo Mtei Mult Multani Myanmar Mymr Nabataean Nag_Mundari Nagm Nand Nandinagari Narb
Nbat New_Tai_Lue Newa Nko Nkoo Nshu Nushu Nyiakeng_Puachue_Hmong Ogam Ogham Ol_Chiki Ol_Onal Olck
Old_Hungarian Old_Italic Old_North_Arabian Old_Permic Old_Persian Old_Sogdian Old_South_Arabian
Old_Turkic Old_Uyghur Onao Oriya Orkh Orya Osage Osge Osma Osmanya Ougr Pahawh_Hmong Palm Palmyrene
Pau_Cin_Hau Pauc Perm Phag Phags_Pa Phli Phlp Phnx Phoenician Plrd Prti Psalter_Pahlavi Qaac Qaai
Rejang Rjng Rohg Runic Runr Samaritan Samr Sarb Saur Saurashtra Sgnw Sharada Shavian Shaw Shrd Sidd
Siddham SignWriting Sind Sinh Sinhala Sogd Sogdian Sogo Sora Sora_Sompeng Soyo Soyombo Sund
Sundanese Sunu Sunuwar Sylo Syloti_Nagri Syrc Syriac Tagalog Tagb Tagbanwa Tai_Le Tai_Tham Tai_Viet
Takr Takri Tale Talu Tamil Taml Tang Tangsa Tangut Tavt Telu Telugu Tfng Tglg Thaa Thaana Thai
Tibetan Tibt Tifinagh Tirh Tirhuta Tnsa Todhri Todr Toto Tulu_Tigalari Tutg Ugar Ugaritic Unknown
Vai Vaii Vith Vithkuqi Wancho Wara Warang_Citi Wcho Xpeo Xsux Yezi Yezidi Yi Yiii Zanabazar_Square
Zanb Zinh Zyyy Zzzz
`)
})
