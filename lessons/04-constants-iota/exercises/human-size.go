package size

// Write the constants KB, MB and GB with iota (1 << 10, 1 << 20, 1 << 30), then Human.

// Human formats a number of bytes for people: below 1 KB it prints the bytes ("512 B");
// otherwise the largest unit that fits, with one decimal ("1.5 KB", "2.0 GB").
func Human(n int64) string {
	panic("TODO: declare KB, MB, GB with iota and 1 << (10 * iota), then pick the unit with fmt.Sprintf(\"%.1f KB\", float64(n)/KB)")
}
