package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"
)

// Errors from the standard library: lower case, no full stop, and each one
// says which operation failed and on what.
func main() {
	_, err := strconv.Atoi("12a")
	fmt.Println(err)
	_, err = os.Open("app.json")
	fmt.Println(err)
	err = json.Unmarshal([]byte(`{"port": }`), new(any))
	fmt.Println(err)
	_, err = url.Parse("http://[::1")
	fmt.Println(err)
	_, err = time.ParseDuration("5 minutes")
	fmt.Println(err)
}
