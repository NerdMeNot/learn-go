package orders

import (
	"encoding/json"
	"reflect"
	"testing"
)

var want = Order{
	ID:       7,
	Customer: "Ada",
	Lines:    []Line{{"TEA-1", 2}, {"MUG-3", 1}},
	Tags:     map[string]bool{"gift": true, "rush": true},
}

const input = "7;Ada;TEA-1:2,MUG-3:1x;gift,rush"

// reflect.DeepEqual says whether, not where.
func TestParseDeepEqual(t *testing.T) {
	if got := Parse(input); !reflect.DeepEqual(got, want) {
		t.Errorf("Parse = %+v\nwant    %+v", got, want)
	}
}

// Indented JSON of both sides, compared line by line, says where.
func TestParseJSONDiff(t *testing.T) {
	got := Parse(input)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Parse(%q) differs:\n%s", input, lineDiff(asJSON(t, want), asJSON(t, got)))
	}
}

func asJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
