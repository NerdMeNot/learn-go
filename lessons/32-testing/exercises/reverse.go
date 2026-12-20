package text

// Reverse returns s with its characters (runes) in the opposite order. Text that
// is not valid UTF-8 cannot be reversed by character, so it is an error.
func Reverse(s string) (string, error) {
	panic("TODO: return an error if !utf8.ValidString(s); otherwise reverse []rune(s), not []byte(s)")
}
