package share

// Share splits total items between people: how many each gets, and how many
// are left over. Share(17, 5) is 3 each with 2 left.
// With no people, nobody gets anything and every item is left over:
// Share(17, 0) is 0 each with 17 left (dividing by zero would panic).
func Share(total, people int) (each, left int) {
	panic("TODO: return total/people and total%people, but check for people == 0 first")
}
