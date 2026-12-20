package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"sync"

	"example.com/tasks/api"
)

// Server is the only code we write. The compiler checks it against the spec.
type Server struct {
	mu    sync.Mutex
	tasks []api.Task
}

var _ api.StrictServerInterface = (*Server)(nil)

func (s *Server) ListTasks(ctx context.Context, req api.ListTasksRequestObject) (api.ListTasksResponseObject, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return api.ListTasks200JSONResponse(s.tasks), nil
}

func (s *Server) CreateTask(ctx context.Context, req api.CreateTaskRequestObject) (api.CreateTaskResponseObject, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := api.Task{Id: int64(len(s.tasks) + 1), Title: req.Body.Title, Note: req.Body.Note}
	s.tasks = append(s.tasks, t)
	return api.CreateTask201JSONResponse(t), nil
}

func (s *Server) GetTask(ctx context.Context, req api.GetTaskRequestObject) (api.GetTaskResponseObject, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.tasks {
		if t.Id == req.Id {
			return api.GetTask200JSONResponse(t), nil
		}
	}
	return api.GetTask404JSONResponse{Message: fmt.Sprintf("no task %d", req.Id)}, nil
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /openapi.json", func(w http.ResponseWriter, r *http.Request) {
		spec, err := api.GetSpecJSON()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(spec)
	})
	ts := httptest.NewServer(api.HandlerFromMux(api.NewStrictHandler(&Server{}, nil), mux))
	defer ts.Close()

	c, err := api.NewClientWithResponses(ts.URL)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	note := "before 9am"
	created, err := c.CreateTaskWithResponse(ctx, api.NewTask{Title: "Write the spec", Note: &note})
	if err != nil {
		log.Fatal(err)
	}
	t := created.JSON201
	fmt.Printf("%d created #%d %q note=%q done=%v\n", created.StatusCode(), t.Id, t.Title, *t.Note, t.Done)

	if _, err := c.CreateTaskWithResponse(ctx, api.NewTask{Title: "Run it"}); err != nil {
		log.Fatal(err)
	}

	got, err := c.GetTaskWithResponse(ctx, 2)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d fetched #%d %q note=%v\n", got.StatusCode(), got.JSON200.Id, got.JSON200.Title, got.JSON200.Note)

	missing, err := c.GetTaskWithResponse(ctx, 99)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d %s\n", missing.StatusCode(), missing.JSON404.Message)

	list, err := c.ListTasksWithResponse(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d listed %d tasks\n", list.StatusCode(), len(*list.JSON200))

	resp, err := http.Get(ts.URL + "/openapi.json")
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	var doc struct {
		Info struct{ Title, Version string }
	}
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d %s: %s %s\n", resp.StatusCode, resp.Header.Get("Content-Type"), doc.Info.Title, doc.Info.Version)
}
