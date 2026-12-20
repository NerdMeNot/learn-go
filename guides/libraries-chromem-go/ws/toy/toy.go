// Package toy is a stand-in for an embedding model, so the pages can run with no
// API key and no model. It knows four ideas and a handful of words for each, and
// that list was written by hand. A real model learns this from huge amounts of text.
package toy

import (
	"context"
	"errors"
	"math"
	"strings"
	"unicode"
)

// Dims is the length of every vector: one slot per idea.
const Dims = 4

// Slot 0 is "money back", 1 is "getting into your account", 2 is "delivery",
// 3 is "stopping a subscription".
var ideas = map[string]int{
	"refund": 0, "reimbursement": 0, "reimburse": 0, "repayment": 0, "money": 0, "compensation": 0,
	"password": 1, "login": 1, "credentials": 1, "locked": 1, "reset": 1, "username": 1,
	"parcel": 2, "courier": 2, "tracking": 2, "package": 2, "delivery": 2, "ships": 2,
	"cancel": 3, "unsubscribe": 3, "membership": 3, "subscription": 3, "renewal": 3,
}

// Raw counts how many words of each idea the text has. The vector is not
// normalized: a longer text gives a longer vector.
func Raw(_ context.Context, text string) ([]float32, error) {
	v := make([]float32, Dims)
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) })
	for _, w := range words {
		slot, ok := ideas[w]
		if !ok {
			slot, ok = ideas[strings.TrimSuffix(w, "s")]
		}
		if ok {
			v[slot]++
		}
	}
	return v, nil
}

// Embed is Raw scaled to length 1, which is what chromem-go asks an
// EmbeddingFunc to return.
func Embed(ctx context.Context, text string) ([]float32, error) {
	v, _ := Raw(ctx, text)
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	if sum == 0 {
		return nil, errors.New("toy: no word I know in " + text)
	}
	n := float32(math.Sqrt(sum))
	for i := range v {
		v[i] /= n
	}
	return v, nil
}

// FAQ is the little help-centre every program on the page searches.
var FAQ = []Doc{
	{"refunds", "billing", "Refunds arrive five days after we receive your parcel."},
	{"password", "support", "Locked out? Reset your password and try again."},
	{"delivery", "support", "Your parcel ships within two days, and the courier sends a tracking link."},
	{"cancel", "billing", "You can cancel your membership at any time. We refund the unused months."},
}

// Doc is one help article.
type Doc struct {
	ID, Team, Text string
}
