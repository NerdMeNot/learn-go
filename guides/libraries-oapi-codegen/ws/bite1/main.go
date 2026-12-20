package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"

	middleware "github.com/oapi-codegen/nethttp-middleware"

	"example.com/tasks/api"
)

// server fills in only the two handlers this program calls.
type server struct{ api.StrictServerInterface }

func (server) ListTasks(ctx context.Context, req api.ListTasksRequestObject) (api.ListTasksResponseObject, error) {
	fmt.Printf("    handler ran with limit=%d\n", *req.Params.Limit)
	return api.ListTasks200JSONResponse{}, nil
}

func (server) CreateTask(ctx context.Context, req api.CreateTaskRequestObject) (api.CreateTaskResponseObject, error) {
	fmt.Printf("    handler ran with title=%q\n", req.Body.Title)
	return api.CreateTask201JSONResponse{Id: 1, Title: req.Body.Title}, nil
}

func try(h http.Handler, method, target, body string) {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	fmt.Printf("  %s %s %s\n    -> %d %s\n", method, target, body, rec.Code, strings.TrimSpace(rec.Body.String()))
}

func main() {
	plain := api.Handler(api.NewStrictHandler(server{}, nil))

	spec, err := api.GetSpec()
	if err != nil {
		log.Fatal(err)
	}
	checked := middleware.OapiRequestValidator(spec)(plain)

	for _, h := range []struct {
		name string
		h    http.Handler
	}{{"generated handler alone", plain}, {"with the validator in front", checked}} {
		fmt.Println(h.name)
		try(h.h, "GET", "/tasks?limit=1000", "")
		try(h.h, "POST", "/tasks", `{"title":""}`)
		try(h.h, "POST", "/tasks", `{}`)
	}
}
