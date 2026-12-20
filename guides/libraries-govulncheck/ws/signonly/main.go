// The same old golang-jwt/jwt/v4 v4.5.1, but this service only signs tokens. It never parses one.
package main

import (
	"fmt"

	"github.com/golang-jwt/jwt/v4"
)

func main() {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "42"})
	signed, err := token.SignedString([]byte("not-a-real-secret"))
	fmt.Println(len(signed) > 0, err)
}
