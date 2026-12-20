// Command health prints the health signals of Go modules as one table:
// the newest version and the day it was published (proxy.golang.org), the
// licence, known advisories and the OpenSSF Scorecard (api.deps.dev), and for
// GitHub repositories whether the repository is archived and when it was last
// pushed to (api.github.com, one request per repository).
//
//	go run . github.com/go-chi/chi/v5@v5.5.0 github.com/gin-gonic/gin
//
// A module may name the version a page uses (module@version); the table then
// shows it beside the newest one. Anything a service does not answer (a
// timeout, GitHub's rate limit for requests without a token) is printed as
// "unknown", never guessed. With -strict the command exits 1 when a module is
// deprecated, its repository is archived, or the version in use has a known
// advisory.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
)

const unknown = "unknown"

var client = &http.Client{Timeout: 20 * time.Second}

// errRateLimited: GitHub refused the request because the hourly limit is used up.
var errRateLimited = errors.New("rate limited")

// getJSON fetches url and decodes the JSON body into v.
func getJSON(rawURL string, v any, header map[string]string) error {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "learninggo-libraries-health")
	for k, val := range header {
		req.Header.Set(k, val)
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests ||
		(resp.StatusCode == http.StatusForbidden && resp.Header.Get("X-Ratelimit-Remaining") == "0") {
		return errRateLimited
	}
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, resp.Body)
		return fmt.Errorf("%s: %s", rawURL, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

// escapePath is the module proxy's case encoding: each capital letter becomes
// "!" and the letter in lower case (https://go.dev/ref/mod#goproxy-protocol).
func escapePath(p string) string {
	var b strings.Builder
	for _, r := range p {
		if 'A' <= r && r <= 'Z' {
			b.WriteByte('!')
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}

type proxyInfo struct {
	Version string
	Time    time.Time
}

func latest(module string) (proxyInfo, error) {
	var info proxyInfo
	err := getJSON("https://proxy.golang.org/"+escapePath(module)+"/@latest", &info, nil)
	return info, err
}

// nextMajor is the path of the next major version of module: chi/v5 -> chi/v6,
// gin (v0 or v1) -> gin/v2. gopkg.in paths are left alone.
func nextMajor(module string) string {
	if strings.HasPrefix(module, "gopkg.in/") {
		return ""
	}
	i := strings.LastIndex(module, "/v")
	if i >= 0 {
		if n, err := strconv.Atoi(module[i+2:]); err == nil && n >= 2 {
			return module[:i] + "/v" + strconv.Itoa(n+1)
		}
	}
	return module + "/v2"
}

type depsVersion struct {
	PublishedAt      time.Time
	IsDeprecated     bool
	DeprecatedReason string
	Licenses         []string
	AdvisoryKeys     []struct{ ID string }
	Links            []struct{ Label, URL string }
	RelatedProjects  []struct {
		ProjectKey   struct{ ID string }
		RelationType string
	}
}

func depsDevVersion(module, version string) (depsVersion, error) {
	var v depsVersion
	err := getJSON("https://api.deps.dev/v3/systems/go/packages/"+url.PathEscape(module)+
		"/versions/"+url.PathEscape(version), &v, nil)
	return v, err
}

type depsProject struct {
	Scorecard *struct {
		OverallScore float64
		Date         time.Time
	}
}

func depsDevProject(id string) (depsProject, error) {
	var p depsProject
	err := getJSON("https://api.deps.dev/v3/projects/"+url.PathEscape(id), &p, nil)
	return p, err
}

type githubRepo struct {
	Archived bool
	PushedAt time.Time `json:"pushed_at"`
}

func github(repo string) (githubRepo, error) {
	var r githubRepo
	h := map[string]string{"Accept": "application/vnd.github+json"}
	if tok := os.Getenv("GITHUB_TOKEN"); tok != "" {
		h["Authorization"] = "Bearer " + tok
	}
	err := getJSON("https://api.github.com/repos/"+repo, &r, h)
	return r, err
}

type row struct {
	module, pinned, latest, released, licence, advisories, scorecard, repo, archived, pushed string
}

func day(t time.Time) string { return t.UTC().Format("2006-01-02") }

func main() {
	strict := flag.Bool("strict", false, "exit 1 if a module is deprecated, archived, or has a known advisory")
	flag.Parse()
	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: health [-strict] module[@version] ...")
		os.Exit(2)
	}

	var rows []row
	var notes []string
	flagged := false
	githubLimited := false
	note := func(format string, a ...any) { notes = append(notes, fmt.Sprintf(format, a...)) }

	for _, arg := range flag.Args() {
		module, pinned, _ := strings.Cut(arg, "@")
		r := row{module: module, pinned: pinned, latest: unknown, released: unknown, licence: unknown,
			advisories: unknown, scorecard: unknown, repo: unknown, archived: unknown, pushed: unknown}
		if pinned == "" {
			r.pinned = "-"
		}

		info, err := latest(module)
		if err != nil {
			note("%s: proxy.golang.org: %v", module, err)
		} else {
			r.latest, r.released = info.Version, day(info.Time)
			if pinned != "" && pinned != info.Version {
				note("%s: the page uses %s; the newest is %s", module, pinned, info.Version)
			}
		}
		if next := nextMajor(module); next != "" {
			if n, err := latest(next); err == nil {
				note("%s: a newer major version exists: %s %s (%s)", module, next, n.Version, day(n.Time))
			}
		}

		// deps.dev knows the licence, advisories and repository of each version.
		// Advisories are those of the version the page uses, or of the newest.
		version := pinned
		if version == "" {
			version = info.Version
		}
		if version != "" {
			v, err := depsDevVersion(module, version)
			if err != nil {
				note("%s: api.deps.dev: %v", module, err)
			} else {
				if len(v.Licenses) > 0 {
					r.licence = strings.Join(v.Licenses, ", ")
				}
				r.advisories = strconv.Itoa(len(v.AdvisoryKeys))
				for _, a := range v.AdvisoryKeys {
					note("%s@%s: advisory %s (https://deps.dev/advisory/osv/%s)", module, version, a.ID, a.ID)
					flagged = true
				}
				if v.IsDeprecated {
					note("%s: deprecated: %s", module, strings.TrimPrefix(v.DeprecatedReason, "Module deprecated: "))
					flagged = true
				}
				for _, p := range v.RelatedProjects {
					if p.RelationType == "SOURCE_REPO" {
						r.repo = p.ProjectKey.ID
					}
				}
				if r.repo == unknown {
					for _, l := range v.Links {
						if l.Label == "SOURCE_REPO" {
							r.repo = strings.TrimPrefix(l.URL, "https://")
						}
					}
				}
			}
		}

		// OpenSSF Scorecard (https://scorecard.dev) checks GitHub and GitLab repositories only.
		switch {
		case strings.HasPrefix(r.repo, "github.com/") || strings.HasPrefix(r.repo, "gitlab.com/"):
			if p, err := depsDevProject(r.repo); err == nil {
				r.scorecard = "none"
				if p.Scorecard != nil {
					r.scorecard = strconv.FormatFloat(p.Scorecard.OverallScore, 'f', 1, 64)
				}
			}
		case r.repo != unknown:
			r.scorecard = "n/a"
		}

		if gh, ok := strings.CutPrefix(r.repo, "github.com/"); ok {
			if !githubLimited {
				repo, err := github(gh)
				switch {
				case errors.Is(err, errRateLimited):
					githubLimited = true
				case err != nil:
					note("%s: api.github.com: %v", module, err)
				default:
					r.archived, r.pushed = "no", day(repo.PushedAt)
					if repo.Archived {
						r.archived = "yes"
						note("%s: the repository %s is archived", module, r.repo)
						flagged = true
					}
				}
			}
		} else if r.repo != unknown {
			r.archived, r.pushed = "n/a", "n/a"
		}
		rows = append(rows, r)
	}
	if githubLimited {
		note("api.github.com: rate limit reached; archived and last push are unknown for the rest")
	}

	// The USED column only when some module names the version a page uses.
	used := false
	for _, r := range rows {
		used = used || r.pinned != "-"
	}
	fmt.Printf("Checked %s (UTC): proxy.golang.org, api.deps.dev, api.github.com\n\n", day(time.Now()))
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	cells := func(r row) []string {
		c := []string{r.module, r.pinned, r.latest, r.released, r.licence, r.advisories, r.scorecard, r.repo, r.archived, r.pushed}
		if !used {
			c = append(c[:1], c[2:]...)
		}
		return c
	}
	fmt.Fprintln(w, strings.Join(cells(row{"MODULE", "USED", "NEWEST", "RELEASED", "LICENCE", "ADVISORIES", "SCORECARD", "REPOSITORY", "ARCHIVED", "LAST PUSH"}), "\t"))
	for _, r := range rows {
		fmt.Fprintln(w, strings.Join(cells(r), "\t"))
	}
	w.Flush()
	if len(notes) > 0 {
		fmt.Println()
		for _, n := range notes {
			fmt.Println("- " + n)
		}
	}
	if *strict && flagged {
		fmt.Println("\nattention: a module above is deprecated, archived or has an advisory")
		os.Exit(1)
	}
}
