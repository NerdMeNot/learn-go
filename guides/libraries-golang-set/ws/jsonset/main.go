// Sets marshal to JSON arrays. Can a struct with a Set field read one back?
package main

import (
	"encoding/json"
	"fmt"

	mapset "github.com/deckarep/golang-set/v3"
)

type Post struct {
	Title string
	Tags  mapset.Set[string]
}

func main() {
	out, err := json.Marshal(Post{"Sets", mapset.NewSet("go")})
	fmt.Println(string(out), err)

	var p Post
	err = json.Unmarshal(out, &p)
	fmt.Println("empty Post:     ", p.Tags, err)

	p = Post{Tags: mapset.NewSet[string]()}
	err = json.Unmarshal(out, &p)
	fmt.Println("Tags set first: ", p.Tags, err)
}
