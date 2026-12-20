// Package fakeblob is a tiny stand-in for Azure Blob Storage, just enough for
// the programs on this page. It is NOT Azure and not Azurite: it keeps blobs
// in a map and answers the handful of requests the examples make.
package fakeblob

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"time"
)

// Account is the account name the stand-in expects as the first path segment,
// the same way Azurite does for an address that is an IP.
const Account = "devstoreaccount1"

// Server is the stand-in. URL is its address, including the account.
type Server struct {
	*httptest.Server
	URL string

	mu        sync.Mutex
	blobs     map[string][]byte
	Requests  []string // "METHOD path?query" of every request, in order
	UserAgent string   // the User-Agent header of the last request
}

// New starts a stand-in on a local port.
func New() *Server {
	s := &Server{blobs: map[string][]byte{}}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	s.URL = s.Server.URL + "/" + Account
	return s
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	line := r.Method + " " + r.URL.Path
	if r.URL.RawQuery != "" {
		line += "?" + r.URL.RawQuery
	}
	s.Requests = append(s.Requests, line)
	s.UserAgent = r.Header.Get("User-Agent")

	rest := strings.TrimPrefix(r.URL.Path, "/"+Account+"/")
	container, blob, _ := strings.Cut(rest, "/")
	w.Header().Set("x-ms-version", "2025-05-05")
	w.Header().Set("x-ms-request-id", "00000000-0000-0000-0000-000000000000")
	w.Header().Set("Last-Modified", time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC).Format(http.TimeFormat))
	w.Header().Set("ETag", `"0x1"`)

	switch {
	case r.Method == http.MethodGet && r.URL.Query().Get("comp") == "list":
		names := []string{}
		for key := range s.blobs {
			if name, ok := strings.CutPrefix(key, container+"/"); ok {
				names = append(names, name)
			}
		}
		sort.Strings(names)
		w.Header().Set("Content-Type", "application/xml")
		fmt.Fprint(w, `<?xml version="1.0" encoding="utf-8"?><EnumerationResults ContainerName="`+container+`"><Blobs>`)
		for _, n := range names {
			fmt.Fprintf(w, "<Blob><Name>%s</Name><Properties><Content-Length>%d</Content-Length></Properties></Blob>",
				n, len(s.blobs[container+"/"+n]))
		}
		fmt.Fprint(w, `</Blobs><NextMarker /></EnumerationResults>`)
	case r.Method == http.MethodPut && blob != "":
		body := make([]byte, r.ContentLength)
		r.Body.Read(body)
		s.blobs[container+"/"+blob] = body
		w.WriteHeader(http.StatusCreated)
	case r.Method == http.MethodGet && blob != "":
		data, ok := s.blobs[container+"/"+blob]
		if !ok {
			w.Header().Set("x-ms-error-code", "BlobNotFound")
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `<?xml version="1.0" encoding="utf-8"?><Error><Code>BlobNotFound</Code><Message>The specified blob does not exist.</Message></Error>`)
			return
		}
		w.Header().Set("x-ms-blob-type", "BlockBlob")
		w.Header().Set("Content-Length", fmt.Sprint(len(data)))
		w.Write(data)
	default:
		w.WriteHeader(http.StatusBadRequest)
	}
}
