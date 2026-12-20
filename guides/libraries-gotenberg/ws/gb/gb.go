// Package gb is the whole "client": Gotenberg takes multipart/form-data, so
// all a client has to do is build one.
package gb

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
)

// BaseURL is where the server from ./server listens.
var BaseURL = "http://localhost:3000"

// File is one upload, sent under the form field "files".
type File struct {
	Name string
	Data []byte
}

// Reply is what came back: status, headers and the whole body.
type Reply struct {
	Status int
	Header http.Header
	Body   []byte
}

// Post sends fields and files to a route and reads the whole answer.
func Post(route string, fields map[string]string, files ...File) (Reply, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	for k, v := range fields {
		if err := w.WriteField(k, v); err != nil {
			return Reply{}, err
		}
	}
	for _, f := range files {
		part, err := w.CreateFormFile("files", f.Name)
		if err != nil {
			return Reply{}, err
		}
		if _, err := part.Write(f.Data); err != nil {
			return Reply{}, err
		}
	}
	if err := w.Close(); err != nil {
		return Reply{}, err
	}

	resp, err := http.Post(BaseURL+route, w.FormDataContentType(), &body)
	if err != nil {
		return Reply{}, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	return Reply{Status: resp.StatusCode, Header: resp.Header, Body: data}, err
}
