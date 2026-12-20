package main

import (
	"fmt"

	"example.com/gv/app/shop"
	"example.com/gv/app/shop/generated"
)

func main() {
	var c shop.Converter = &generated.ConverterImpl{}

	users := []shop.User{
		{ID: 1, Name: "Ada", Email: "ada@example.com", PasswordHash: "x1", Address: shop.Address{Street: "1 Main St", City: "Leeds"}, Tags: []string{"admin"}},
		{ID: 2, Name: "Grace", Email: "grace@example.com", PasswordHash: "x2", Address: shop.Address{Street: "2 Side St", City: "Oslo"}},
	}

	views := c.ToViews(users)
	for _, v := range views {
		fmt.Printf("%+v\n", v)
	}

	// The slice in the view is a copy: changing it leaves the user alone.
	views[0].Tags[0] = "changed"
	fmt.Println(users[0].Tags, views[0].Tags)

	// Second user had no tags (nil). The view's tags are nil too.
	fmt.Println(users[1].Tags == nil, views[1].Tags == nil)
}
