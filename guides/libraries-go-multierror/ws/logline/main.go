package main

import (
	"errors"
	"log"

	"github.com/hashicorp/go-multierror"
)

func main() {
	log.SetFlags(0)

	err := multierror.Append(nil, errors.New("cache: unsaved entries"), errors.New("db: already closed"))
	log.Println("level=error msg=shutdown err=" + err.Error())
	log.Println("level=info msg=exiting")
}
