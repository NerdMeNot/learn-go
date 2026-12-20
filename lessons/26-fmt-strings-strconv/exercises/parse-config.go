package config

// Parse reads "key = value" lines into a map. White space around keys and
// values is trimmed; blank lines and lines starting with "#" are skipped. A
// value may itself contain "=" (only the first one separates). A line with no
// "=" is an error that names its line number: `line 3: missing "="`.
func Parse(text string) (map[string]string, error) {
	panic(`TODO: for each line (strings.Split(text, "\n")), skip blanks and "#" comments, then strings.Cut(line, "=")`)
}
