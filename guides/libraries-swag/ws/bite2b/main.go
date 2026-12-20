// A handler with a made-up HTTP method in its route.
package main

// main holds the general API info for swag.
//
//	@title		Method API
//	@version	1.0
func main() {}

// a has a typo in its HTTP method.
//
//	@Summary	First
//	@Success	200	{string}	string
//	@Router		/a [gett]
func a() {}
