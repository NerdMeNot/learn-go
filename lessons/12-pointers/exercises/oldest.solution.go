package people

type Person struct {
	Name string
	Age  int
}

// Oldest returns a pointer to the oldest person in the slice itself, so the
// caller can change it, or nil when the slice is empty. On a tie, the first wins.
func Oldest(people []Person) *Person {
	var best *Person
	for i := range people {
		if best == nil || people[i].Age > best.Age {
			best = &people[i]
		}
	}
	return best
}
