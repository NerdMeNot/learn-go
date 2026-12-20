package parse

import (
	"fmt"
	"testing"
)

func TestWords(t *testing.T) {
	if got := len(Words("a b c")); got != 3 {
		t.Errorf("Words: got %d words, want 3", got)
	}
}

// An underscore is fine in a test name: TestWords_empty.
func TestWords_empty(t *testing.T) {
	if got := Words(""); len(got) != 0 {
		t.Errorf("Words(\"\"): got %q, want none", got)
	}
}

// Example + the function's name: shown in the docs under Words, and run as a test.
func ExampleWords() {
	fmt.Println(Words("go is fun"))
	// Output: [go is fun]
}
