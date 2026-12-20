package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"signup/model"
	"signup/service"
	"strconv"
)

type UserHandler struct {
	svc service.UserService
}

func New(svc service.UserService) http.Handler {
	h := &UserHandler{svc: svc}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /users", h.create)
	mux.HandleFunc("GET /users/{id}", h.get)
	return mux
}

func (h *UserHandler) create(w http.ResponseWriter, r *http.Request) {
	var u model.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, "that isn't JSON", http.StatusBadRequest)
		return
	}
	u, err := h.svc.SignUp(r.Context(), u)
	if err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(u)
}

func (h *UserHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "that isn't a user id", http.StatusBadRequest)
		return
	}
	u, err := h.svc.Find(r.Context(), id)
	if err != nil {
		fail(w, r, err)
		return
	}
	json.NewEncoder(w).Encode(u)
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, model.ErrNoEmail):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, model.ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, model.ErrEmailTaken):
		http.Error(w, err.Error(), http.StatusConflict)
	default:
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		http.Error(w, "something went wrong", http.StatusInternalServerError)
	}
}
