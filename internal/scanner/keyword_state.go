// Port of keyword_state.dart.

package scanner

import "sync"

const keywordStateBlockSize = 59

// KeywordState is an offset into the keyword trie table.
type KeywordState int

// keywordStateTable is filled once, by the first scanner, not in init(): building it cost 48 KB
// before main in every dartgo command. Scanners read it without a lock after that.
var keywordStateTable []uint16

var ensureKeywordStateTable = sync.OnceFunc(func() { keywordStateTable = createKeywordStateTable() })

func (s KeywordState) IsNull() bool { return s == 0 }

func (s KeywordState) Keyword() *Keyword {
	keywordIndexPlusOne := keywordStateTable[s]
	if keywordIndexPlusOne == 0 {
		return nil
	}
	return KeywordValues[keywordIndexPlusOne-1]
}

func (s KeywordState) Next(next int) KeywordState {
	return KeywordState(keywordStateTable[int(s)+next-C_A+1])
}

func KeywordStateTable() KeywordState { return keywordStateBlockSize }

func createKeywordStateTable() []uint16 {
	table := make([]uint16, 297*keywordStateBlockSize)
	nextEmpty := 2 * keywordStateBlockSize
	for i, keyword := range KeywordValues {
		lexeme := keyword.Lexeme
		offset := keywordStateBlockSize
		for j := 0; j < len(lexeme); j++ {
			charOffset := int(lexeme[j]) - C_A
			link := int(table[offset+1+charOffset])
			if link == 0 {
				table[offset+1+charOffset] = uint16(nextEmpty)
				offset = nextEmpty
				nextEmpty += keywordStateBlockSize
			} else {
				offset = link
			}
		}
		table[offset] = uint16(i + 1)
	}
	return table
}
