// Two authors with one email: which way round does errors.Is match Bob's unique-constraint error?
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"github.com/aarondl/opt/omit"
	"github.com/stephenafamo/bob"
	_ "modernc.org/sqlite"

	"example.com/shop/dberrors"
	"example.com/shop/models"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx := context.Background()
	sqlDB, err := sql.Open("sqlite", "shop.db")
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	db := bob.NewDB(sqlDB)

	signUp := func(name string) error {
		_, err := models.Authors.Insert(&models.AuthorSetter{
			Name:  omit.From(name),
			Email: omit.From("ursula@example.com"),
		}).One(ctx, db)
		return err
	}
	if err := signUp("Ursula"); err != nil {
		return err
	}
	err = signUp("Ursula again")
	fmt.Println("error:", err)
	fmt.Println()
	fmt.Println("errors.Is(err, dberrors.ErrUniqueConstraint):", errors.Is(err, dberrors.ErrUniqueConstraint))
	fmt.Println("errors.Is(dberrors.ErrUniqueConstraint, err):", errors.Is(dberrors.ErrUniqueConstraint, err))
	fmt.Println("the email constraint on its own:", dberrors.AuthorErrors.ErrUniqueSqliteAutoindexAuthors1.Is(err))
	fmt.Println("the primary key constraint:", dberrors.AuthorErrors.ErrUniquePkMainAuthors.Is(err))
	return nil
}
