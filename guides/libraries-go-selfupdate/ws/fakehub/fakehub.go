// Package fakehub is a tiny stand-in for the GitHub Releases API, so the
// programs on this page can run without a real repository or an account.
package fakehub

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
)

type Asset struct {
	Name string
	Body []byte
}

type Release struct {
	Tag        string
	Prerelease bool
	Assets     []Asset
}

// Sum returns a line for a checksums.txt file: "<sha256>  <name>".
func Sum(name string, body []byte) string {
	return fmt.Sprintf("%x  %s\n", sha256.Sum256(body), name)
}

// Start serves the releases of owner/repo. Point go-selfupdate at
// server.URL + "/api/v3/" and it believes it is talking to GitHub Enterprise.
func Start(owner, repo string, releases []Release) *httptest.Server {
	bodies := map[int][]byte{}
	var list []map[string]any
	mux := http.NewServeMux()
	prefix := "/api/v3/repos/" + owner + "/" + repo
	mux.HandleFunc("GET "+prefix+"/releases", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(list)
	})
	mux.HandleFunc("GET "+prefix+"/releases/assets/{id}", func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.Atoi(r.PathValue("id"))
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write(bodies[n])
	})
	srv := httptest.NewServer(mux)
	id := 0
	for _, rel := range releases {
		var assets []map[string]any
		for _, a := range rel.Assets {
			id++
			bodies[id] = a.Body
			assets = append(assets, map[string]any{
				"id":                   id,
				"name":                 a.Name,
				"size":                 len(a.Body),
				"browser_download_url": srv.URL + "/download/" + rel.Tag + "/" + a.Name,
			})
		}
		id++
		list = append(list, map[string]any{
			"id": id, "tag_name": rel.Tag, "name": rel.Tag,
			"prerelease": rel.Prerelease, "draft": false,
			"html_url": srv.URL + "/" + owner + "/" + repo + "/releases/tag/" + rel.Tag,
			"assets":   assets,
		})
	}
	return srv
}
