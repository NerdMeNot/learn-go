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

		var paid int
		err := db.QueryRow(`SELECT paid FROM orders WHERE id = ?`, id).Scan(&paid)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "no such order", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Nobody, ever, gets back more than they paid.
		if amount > paid {
			msg := fmt.Sprintf("can't refund $%d: the customer only paid $%d", amount, paid)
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
