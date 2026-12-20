package stack

// Stack is a last-in, first-out stack of ints. Its zero value is an empty
// stack, ready to use.
type Stack []int

// Push adds v on top. It changes the stack, so it needs a pointer receiver.
func (s *Stack) Push(v int) {
	panic("TODO: append v to *s (and store the result back in *s)")
}

// Pop removes the top value and returns it. On an empty stack it returns
// 0, false.
func (s *Stack) Pop() (int, bool) {
	panic("TODO: if len(*s) == 0 return 0, false; else take the last value and shorten *s")
}

// Len only reads, so a value receiver is enough.
func (s Stack) Len() int {
	panic("TODO: return len(s)")
}
