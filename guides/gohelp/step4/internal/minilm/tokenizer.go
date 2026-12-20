package minilm

import (
	"bufio"
	"os"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Tokenizer is BERT's WordPiece tokenizer for an uncased vocabulary: lowercase, strip accents,
// split on spaces and punctuation, then break each word into the longest pieces the
// vocabulary knows ("unbelievable" -> "un", "##bel", "##ie", "##va", "##ble").
type Tokenizer struct {
	vocab map[string]int
	unk   int
	cls   int
	sep   int
}

func LoadTokenizer(vocabPath string) (*Tokenizer, error) {
	f, err := os.Open(vocabPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	t := &Tokenizer{vocab: map[string]int{}}
	sc := bufio.NewScanner(f)
	for i := 0; sc.Scan(); i++ {
		t.vocab[sc.Text()] = i
	}
	t.unk, t.cls, t.sep = t.vocab["[UNK]"], t.vocab["[CLS]"], t.vocab["[SEP]"]
	return t, sc.Err()
}

func isPunct(r rune) bool {
	if (r >= 33 && r <= 47) || (r >= 58 && r <= 64) || (r >= 91 && r <= 96) || (r >= 123 && r <= 126) {
		return true
	}
	return unicode.IsPunct(r)
}

// basicWords lowercases, strips accents and splits into words and single punctuation marks.
func basicWords(text string) []string {
	text = norm.NFD.String(strings.ToLower(text))
	var words []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			words = append(words, string(cur))
			cur = cur[:0]
		}
	}
	for _, r := range text {
		switch {
		case unicode.Is(unicode.Mn, r) || r == 0 || r == 0xfffd || (unicode.IsControl(r) && !unicode.IsSpace(r)):
			// accents and control characters vanish
		case unicode.IsSpace(r):
			flush()
		case isPunct(r):
			flush()
			words = append(words, string(r))
		default:
			cur = append(cur, r)
		}
	}
	flush()
	return words
}

func (t *Tokenizer) wordpiece(word string) []int {
	runes := []rune(word)
	if len(runes) > 100 {
		return []int{t.unk}
	}
	var ids []int
	for start := 0; start < len(runes); {
		end, found := len(runes), -1
		for ; end > start; end-- {
			piece := string(runes[start:end])
			if start > 0 {
				piece = "##" + piece
			}
			if id, ok := t.vocab[piece]; ok {
				found = id
				break
			}
		}
		if found < 0 {
			return []int{t.unk} // one unknown piece makes the whole word [UNK]
		}
		ids = append(ids, found)
		start = end
	}
	return ids
}

// Encode returns [CLS] pieces... [SEP], cut to maxLen tokens in all.
func (t *Tokenizer) Encode(text string, maxLen int) []int {
	ids := []int{t.cls}
	for _, w := range basicWords(text) {
		ids = append(ids, t.wordpiece(w)...)
	}
	if len(ids) > maxLen-1 {
		ids = ids[:maxLen-1]
	}
	return append(ids, t.sep)
}

// Count is how many tokens text takes, before any cut-off.
func (t *Tokenizer) Count(text string) int { return len(t.Encode(text, 1<<30)) }
