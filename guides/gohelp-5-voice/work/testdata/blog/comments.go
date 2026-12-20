package blog

import "fmt"

// Comments is the little label under a blog post.
func Comments(n int) string {
	return fmt.Sprintf("%d comments", n)
}
