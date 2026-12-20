package avatar

import (
	"fmt"
	"testing"
)

func TestInitials(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"two words", "Ada Lovelace", "AL"},
		{"extra spaces", "  Grace   Hopper ", "GH"},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Initials(tt.in); got != tt.want {
				t.Errorf("Initials(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func ExampleInitials() {
	fmt.Println(Initials("Ken Thompson"))
	// Output: KT
}
