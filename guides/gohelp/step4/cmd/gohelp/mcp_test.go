package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"gohelp/internal/testutil"
)

func TestMCPToolsShowsWhatAClientSees(t *testing.T) {
	bin := testutil.BuildBinary(t, "godoc-mcp")
	r := gohelp(t, "", nil, "mcp", "tools", "--", bin, "-root", t.TempDir())
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.err)
	}
	if !strings.HasPrefix(r.out, "server godoc v0.1.0, protocol 2025-11-25, 1 tool(s)\n") {
		t.Errorf("out: %s", r.out)
	}
	var tool struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		InputSchema struct {
			Required []string `json:"required"`
		} `json:"inputSchema"`
		Annotations map[string]bool `json:"annotations"`
	}
	body := r.out[strings.Index(r.out, "{"):]
	if err := json.Unmarshal([]byte(body), &tool); err != nil {
		t.Fatalf("%v\n%s", err, body)
	}
	if tool.Name != "go_doc" || tool.InputSchema.Required[0] != "symbol" || !tool.Annotations["readOnlyHint"] || !strings.Contains(tool.Description, "go doc") {
		t.Errorf("%+v", tool)
	}
}

func TestMCPToolsOnABrokenServer(t *testing.T) {
	r := gohelp(t, "", nil, "mcp", "tools", "--", "sh", "-c", "echo hello; cat")
	if r.code != 1 || !strings.Contains(r.err, "not JSON") {
		t.Errorf("exit %d: %s", r.code, r.err)
	}
	if r := gohelp(t, "", nil, "mcp", "tools", "--", "/no/such/server"); r.code != 1 {
		t.Errorf("exit %d", r.code)
	}
	if r := gohelp(t, "", nil, "mcp"); r.code != 2 {
		t.Errorf("exit %d", r.code)
	}
}

func TestAskUsesAnMCPServersTool(t *testing.T) {
	bin := testutil.BuildBinary(t, "godoc-mcp")
	blog := testutil.CopyBlog(t)
	srv := serveScenario(t, "go-doc")
	// No answers typed: go_doc says it only reads, so nobody is asked.
	r := gohelp(t, "", nil, "ask", "-C", blog, "-mcp", bin+" -root "+blog, "how do I append to a strings.Builder?")
	if r.code != 0 {
		t.Fatalf("exit %d\nout: %s\nerr: %s", r.code, r.out, r.err)
	}
	if strings.Contains(r.out, "allow?") || !strings.Contains(r.out, "> mcp__godoc__go_doc") || !strings.Contains(r.out, "nothing to check") {
		t.Errorf("out: %s", r.out)
	}
	q, _ := srv.Requests()[0].Parsed()
	if got := strings.Join(q.ToolNames(), ","); got != "list_files,read_file,edit_file,run,mcp__godoc__go_doc" {
		t.Errorf("tools on offer: %s", got)
	}
}

func TestAMistakeInTheDocLookupGoesBackToTheModel(t *testing.T) {
	bin := testutil.BuildBinary(t, "godoc-mcp")
	for _, name := range []string{"go-doc-no-such-symbol", "go-doc-flag"} {
		t.Run(name, func(t *testing.T) {
			serveScenario(t, name)
			r := gohelp(t, "", nil, "ask", "-no-tools", "-mcp", bin+" -root "+t.TempDir(), "look it up")
			if r.code != 0 || !strings.Contains(r.out, "error:") {
				t.Errorf("exit %d\nout: %s\nerr: %s", r.code, r.out, r.err)
			}
		})
	}
}

func TestServersAreStoppedWhenTheProgramEnds(t *testing.T) {
	bin := testutil.BuildBinary(t, "godoc-mcp")
	serve(t, fakeSay("done"))
	gohelp(t, "", nil, "ask", "-no-tools", "-mcp", bin+" -root "+t.TempDir(), "hi")
	if _, err := os.Stat("/proc/self"); err != nil {
		t.Skip("needs /proc")
	}
	ents, _ := os.ReadDir("/proc")
	for _, e := range ents {
		if b, err := os.ReadFile("/proc/" + e.Name() + "/cmdline"); err == nil && strings.HasPrefix(string(b), bin+"\x00") {
			t.Errorf("godoc-mcp still running (pid %s)", e.Name())
		}
	}
}
