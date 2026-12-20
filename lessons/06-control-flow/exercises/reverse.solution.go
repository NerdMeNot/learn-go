package flow

// Reverse returns s with its characters in reverse order: "héllo" gives
// "olléh". It must work for any text, not only English letters.
func Reverse(s string) string {
	out := ""
	for _, r := range s {
		out = string(r) + out
	}
	return out
}
