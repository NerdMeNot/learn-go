package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"shop/refunds"
	"shop/store"
	"strconv"
)

func main() {
	orders, err := store.Open("shop.db")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", routes(refunds.New(orders))))
}

func routes(svc *refunds.Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders/{id}/refund", func(w http.ResponseWriter, r *http.Request) {
		id, err1 := strconv.Atoi(r.PathValue("id"))
		amount, err2 := strconv.Atoi(r.FormValue("amount"))
		if err1 != nil || err2 != nil {
			http.Error(w, "that's not a refund", http.StatusBadRequest)
			return
		}

		err := svc.Refund(r.Context(), id, amount)

		var tooMuch refunds.TooMuch
		switch {
		case err == nil:
			fmt.Fprintf(w, "refunded $%d\n", amount)
		case errors.As(err, &tooMuch):
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		case errors.Is(err, refunds.ErrNoOrder):
			http.Error(w, err.Error(), http.StatusNotFound)
		case errors.Is(err, refunds.ErrNotPositive):
			http.Error(w, err.Error(), http.StatusBadRequest)
		default:
			log.Print(err)
			http.Error(w, "something broke on our side", http.StatusInternalServerError)
		}
	})
	return mux
}
