package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os/user"
	"reflect"
)

func main() {
	// Initialisms keep one case: URL, HTTP, ID.
	fmt.Printf("%T %T\n", url.URL{}, http.Request{})
	m, _ := reflect.TypeFor[*http.ServeMux]().MethodByName("ServeHTTP")
	fmt.Println("method:", m.Name)
	f, _ := reflect.TypeFor[http.Request]().FieldByName("RequestURI")
	fmt.Println("field:", f.Name)

	// Older names in the standard library that break the rule, kept for compatibility.
	for _, name := range []string{"Uid", "Gid"} {
		_, ok := reflect.TypeFor[user.User]().FieldByName(name)
		fmt.Println("user.User has", name+":", ok)
	}

	// One-method interfaces: the method name plus -er.
	for _, t := range []reflect.Type{
		reflect.TypeFor[io.Reader](), reflect.TypeFor[io.Writer](),
		reflect.TypeFor[io.Closer](), reflect.TypeFor[fmt.Stringer](),
	} {
		fmt.Printf("%-12s %s\n", t.String(), t.Method(0).Name)
	}
}
