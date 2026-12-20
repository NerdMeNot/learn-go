// Package stack implements a last-in, first-out stack of strings.
//
// # Usage
//
// Make a stack with [New], add to it with [Stack.Push], and take the top
// with [Stack.Pop]:
//
//	s := stack.New()
//	s.Push("a")
//	top, ok := s.Pop()
//
// # Empty stacks
//
// [Stack.Pop] does not panic on an empty stack. It returns:
//   - the empty string as the value
//   - false as ok, as a map lookup does
//
// To split a string first, see [strings.Fields]. The comment syntax is
// described in [Go doc comments].
//
// [Go doc comments]: https://go.dev/doc/comment
package stack

// Stack is a last-in, first-out stack of strings.
// The zero value is an empty stack, ready to use.
type Stack struct {
	items []string
}

// New returns an empty stack.
func New() *Stack { return &Stack{} }

// Push adds s to the top of the stack.
func (st *Stack) Push(s string) { st.items = append(st.items, s) }

// Pop removes the top of the stack and returns it. On an empty stack it
// returns "" and false.
func (st *Stack) Pop() (string, bool) {
	if len(st.items) == 0 {
		return "", false
	}
	top := st.items[len(st.items)-1]
	st.items = st.items[:len(st.items)-1]
	return top, true
}

// Len reports how many items are on the stack.
func (st *Stack) Len() int { return len(st.items) }
