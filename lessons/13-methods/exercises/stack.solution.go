package stack

// Stack is a last-in, first-out stack of ints. Its zero value is an empty
// stack, ready to use.
type Stack []int

// Push adds v on top. It changes the stack, so it needs a pointer receiver.
func (s *Stack) Push(v int) {
	*s = append(*s, v)
}

// Pop removes the top value and returns it. On an empty stack it returns
// 0, false.
func (s *Stack) Pop() (int, bool) {
	if len(*s) == 0 {
		return 0, false
	}
	last := len(*s) - 1
	v := (*s)[last]
	*s = (*s)[:last]
	return v, true
}

// Len only reads, so a value receiver is enough.
func (s Stack) Len() int {
	return len(s)
}
