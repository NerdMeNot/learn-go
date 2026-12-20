// A service that still depends on an old golang-jwt release, golang-jwt/jwt/v4 v4.5.1.
package main

import (
	"fmt"
	"os"

	"github.com/golang-jwt/jwt/v4"
)

func main() {
	secret := []byte("not-a-real-secret")
	token := os.Getenv("TOKEN")
	_, err := jwt.Parse(token, func(t *jwt.Token) (any, error) { return secret, nil },
		jwt.WithValidMethods([]string{"HS256"}))
	fmt.Println("parse:", err)
}
