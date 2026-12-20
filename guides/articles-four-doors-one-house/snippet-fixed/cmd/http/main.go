package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "shop.db")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", routes(db)))
}

func routes(db *sql.DB) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders/{id}/refund", func(w http.ResponseWriter, r *http.Request) {
		id, err1 := strconv.Atoi(r.PathValue("id"))
		amount, err2 := strconv.Atoi(r.FormValue("amount"))
		if err1 != nil || err2 != nil || amount <= 0 {
			http.Error(w, "that's not a refund", http.StatusBadRequest)
			return
		}

		var paid, refunded int
		err := db.QueryRow(`
			SELECT paid, (SELECT coalesce(sum(amount), 0) FROM refunds WHERE order_id = orders.id)
			FROM orders WHERE id = ?`, id).Scan(&paid, &refunded)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "no such order", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Nobody, ever, gets back more than they paid. Not even in two goes.
		if left := paid - refunded; amount > left {
			msg := fmt.Sprintf("can't refund $%d: there's only $%d left on this order", amount, left)
			http.Error(w, msg, http.StatusUnprocessableEntity)
			return
		}

		_, err = db.Exec(`INSERT INTO refunds (order_id, amount) VALUES (?, ?)`, id, amount)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "refunded $%d\n", amount)
	})
	return mux
}
