// Copy writes the source's zero values over the destination. IgnoreEmpty skips them, and so do nil pointer fields.
package main

import (
	"fmt"

	"github.com/jinzhu/copier"
)

type Member struct {
	Name       string
	Age        int
	Newsletter bool
}

// Patch is what a PATCH request carried: only the name.
type Patch struct {
	Name       string
	Age        int
	Newsletter bool
}

// PatchPtr uses pointers, so "not sent" and "sent as zero" are different things.
type PatchPtr struct {
	Name       *string
	Age        *int
	Newsletter *bool
}

func stored() Member {
	return Member{Name: "Ada", Age: 30, Newsletter: true}
}

func main() {
	member := stored()
	err := copier.Copy(&member, &Patch{Name: "Ada L."})
	fmt.Printf("Copy                        %+v  err=%v\n", member, err)

	member = stored()
	err = copier.CopyWithOption(&member, &Patch{Name: "Ada L."}, copier.Option{IgnoreEmpty: true})
	fmt.Printf("IgnoreEmpty                 %+v  err=%v\n", member, err)

	// Now they really do want to unsubscribe.
	member = stored()
	err = copier.CopyWithOption(&member, &Patch{Newsletter: false}, copier.Option{IgnoreEmpty: true})
	fmt.Printf("IgnoreEmpty, false sent     %+v  err=%v\n", member, err)

	member = stored()
	no := false
	err = copier.Copy(&member, &PatchPtr{Newsletter: &no})
	fmt.Printf("pointer fields, false sent  %+v  err=%v\n", member, err)
}
