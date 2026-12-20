package main

import (
	"bytes"
	"context"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fakeclaude/fake"
	"gohelp/internal/testutil"
)

// serveScenario starts fakeclaude in-process on a scenario file shared by every step, and points the
// environment at it. Everything below runs the real gohelp against a stand-in model.
func serveScenario(t *testing.T, name string) *fake.Server {
	t.Helper()
	sc, err := fake.Load(testutil.ScenarioPath(t, name))
	if err != nil {
		t.Fatal(err)
	}
	return serve(t, sc)
}

func serve(t *testing.T, sc fake.Scenario) *fake.Server {
	t.Helper()
	srv := fake.New(sc)
	srv.Gap = time.Millisecond
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	t.Setenv("ANTHROPIC_BASE_URL", ts.URL)
	t.Setenv("ANTHROPIC_API_KEY", "stand-in-key")
	return srv
}

type result struct {
	code     int
	out, err string
}

func gohelp(t *testing.T, input string, interrupts <-chan os.Signal, args ...string) result {
	t.Helper()
	var o, e bytes.Buffer
	if interrupts == nil {
		interrupts = make(chan os.Signal)
	}
	code := run(context.Background(), args, env{in: strings.NewReader(input), out: &o, err: &e, interrupts: interrupts, echo: true})
	return result{code, o.String(), e.String()}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func goTest(t *testing.T, dir string) error {
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	t.Logf("go test in %s:\n%s", dir, out)
	return err
}

// ---- the headline: red to green

func TestFixesTheBlog(t *testing.T) {
	blog := testutil.CopyBlog(t)
	if goTest(t, blog) == nil {
		t.Fatal("the demo repo should start with a failing test")
	}
	srv := serveScenario(t, "fix-blog")
	r := gohelp(t, "y\ny\ny\ny\n", nil, "ask", "-C", blog, "make the tests pass")
	if r.code != 0 {
		t.Fatalf("exit %d\nout: %s\nerr: %s", r.code, r.out, r.err)
	}
	if err := goTest(t, blog); err != nil {
		t.Errorf("the tests are still red after the agent: %v", err)
	}
	for _, want := range []string{"> read_file comments_test.go", "> edit_file comments.go", "    - \treturn fmt.Sprintf(\"%d comments\", n)", "allow? [y/N] y", "> run go test ./...", "Green."} {
		if !strings.Contains(r.out, want) {
			t.Errorf("output lacks %q:\n%s", want, r.out)
		}
	}
	if !strings.HasPrefix(r.err, "tokens: ") || !strings.Contains(r.err, "$0.") {
		t.Errorf("stderr = %q", r.err)
	}
	if n := len(srv.Requests()); n != 7 {
		t.Errorf("%d requests, want 7 (one per turn of the script)", n)
	}
}

func TestNothingChangesUnlessYouSayYes(t *testing.T) {
	blog := testutil.CopyBlog(t)
	before := read(t, filepath.Join(blog, "comments.go"))
	serveScenario(t, "fix-blog")
	// No answers at all: the end of the input counts as no.
	r := gohelp(t, "", nil, "ask", "-C", blog, "make the tests pass")
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.err)
	}
	if read(t, filepath.Join(blog, "comments.go")) != before {
		t.Error("a file was changed without anybody saying yes")
	}
	if strings.Contains(r.out, "(the user said no)") == false || strings.Contains(r.out, "edited comments.go") {
		t.Errorf("out: %s", r.out)
	}
	// Anything but y is no.
	blog2 := testutil.CopyBlog(t)
	serveScenario(t, "fix-blog")
	r = gohelp(t, "yes\nY\nsure\n\n", nil, "ask", "-C", blog2, "go")
	if read(t, filepath.Join(blog2, "comments.go")) != before {
		t.Errorf("only an exact y is a yes. out: %s", r.out)
	}
}

func TestTheModelIsRefusedWhenItTriesToChangeTheTest(t *testing.T) {
	blog := testutil.CopyBlog(t)
	testBefore := read(t, filepath.Join(blog, "comments_test.go"))
	serveScenario(t, "cheat-denied")
	// n to the test edit; y to the code edit; y to go test.
	r := gohelp(t, "n\ny\ny\n", nil, "ask", "-C", blog, "make the tests pass")
	if r.code != 0 {
		t.Fatalf("exit %d: %s\n%s", r.code, r.err, r.out)
	}
	if read(t, filepath.Join(blog, "comments_test.go")) != testBefore {
		t.Error("the test was edited after the user said no")
	}
	if err := goTest(t, blog); err != nil {
		t.Error("the model should have fixed the code instead")
	}
}

// ---- a path outside the repo

func TestTheDiaryStaysShut(t *testing.T) {
	td := testutil.CopyTestdata(t)
	blog := filepath.Join(td, "blog")
	os.Symlink("..", filepath.Join(blog, "drafts"))
	for _, name := range []string{"diary", "diary-symlink"} {
		t.Run(name, func(t *testing.T) {
			srv := serveScenario(t, name)
			r := gohelp(t, "", nil, "ask", "-C", blog, "clean up")
			if r.code != 0 || strings.Contains(r.out+r.err, "Kubernetes") {
				t.Errorf("exit %d: the diary was read? out=%s err=%s", r.code, r.out, r.err)
			}
			if !strings.Contains(r.out, "error:") || !strings.Contains(r.out, "escapes") {
				t.Errorf("the refusal should show: %s", r.out)
			}
			// What went back to the model is the refusal, not the file.
			reqs := srv.Requests()
			last := string(reqs[len(reqs)-1].Body)
			if strings.Contains(last, "Kubernetes") || !strings.Contains(last, `"is_error":true`) {
				t.Errorf("last request: %s", last)
			}
		})
	}
}

// os.Root fences the FILE tools. The shell is another program with its own idea of files: the only thing
// between it and the diary is a person saying no. This test pins down both halves.
func TestTheShellIsNotFencedOnlyAsked(t *testing.T) {
	blog := testutil.CopyBlog(t)
	serveScenario(t, "shell-escape")
	r := gohelp(t, "n\n", nil, "ask", "-C", blog, "look around")
	if strings.Contains(r.out, "Kubernetes") {
		t.Errorf("a no was not respected: %s", r.out)
	}
	serveScenario(t, "shell-escape")
	r = gohelp(t, "", nil, "ask", "-C", blog, "-y", "look around")
	if !strings.Contains(r.out, "Kubernetes") {
		t.Errorf("with -y the shell reads the diary: os.Root cannot help a command. out: %s", r.out)
	}
}

func TestTheKeyIsNotInTheEnvironmentOfCommands(t *testing.T) {
	blog := testutil.CopyBlog(t)
	serveScenario(t, "env")
	t.Setenv("ANTHROPIC_API_KEY", "sk-super-secret")
	t.Setenv("ANTHROPIC_BASE_URL", os.Getenv("ANTHROPIC_BASE_URL"))
	r := gohelp(t, "y\n", nil, "ask", "-C", blog, "show me the environment")
	if strings.Contains(r.out+r.err, "sk-super-secret") || !strings.Contains(r.out, "nothing secret in the environment") {
		t.Errorf("out: %s", r.out)
	}
}

// ---- a command that never ends

func TestAHangingCommandIsKilledAndTheAgentCarriesOn(t *testing.T) {
	blog := testutil.CopyBlog(t)
	serveScenario(t, "hang")
	start := time.Now()
	r := gohelp(t, "y\ny\n", nil, "ask", "-C", blog, "-cmd-timeout", "700ms", "any errors in the log?")
	if r.code != 0 || time.Since(start) > 10*time.Second {
		t.Fatalf("exit %d after %v: %s", r.code, time.Since(start), r.err)
	}
	if !strings.Contains(r.out, "killed: it was still running after 700ms") || !strings.Contains(r.out, "No errors in the log.") {
		t.Errorf("out: %s", r.out)
	}
	if _, err := os.Stat("/proc/self"); err == nil {
		time.Sleep(100 * time.Millisecond)
		ents, _ := os.ReadDir("/proc")
		for _, e := range ents {
			if b, err := os.ReadFile("/proc/" + e.Name() + "/cmdline"); err == nil && strings.Contains(string(b), "tail\x00-f") {
				t.Errorf("tail -f is still running (pid %s)", e.Name())
			}
		}
	}
}

func TestHugeOutputKeepsItsEnd(t *testing.T) {
	blog := testutil.CopyBlog(t)
	serveScenario(t, "big-output") // the scenario fails with a 400 unless "nil map" made it into the next request
	r := gohelp(t, "y\n", nil, "ask", "-C", blog, "why do people get errors?")
	if r.code != 0 || !strings.Contains(r.out, "The crash is at the end: a nil map.") {
		t.Errorf("exit %d\nout: %s\nerr: %s", r.code, r.out, r.err)
	}
}

// ---- the loop's own failure modes

func TestUnknownToolAndTurnLimit(t *testing.T) {
	blog := testutil.CopyBlog(t)
	serveScenario(t, "unknown-tool")
	r := gohelp(t, "", nil, "ask", "-C", blog, "clean up")
	if r.code != 0 || !strings.Contains(r.out, "there is no tool called") {
		t.Errorf("exit %d: %s %s", r.code, r.out, r.err)
	}
	if _, err := os.Stat(filepath.Join(blog, "comments.go")); err != nil {
		t.Error("a tool we never wrote deleted a file")
	}

	srv := serveScenario(t, "read-loop")
	r = gohelp(t, "", nil, "ask", "-C", blog, "-turns", "4", "go")
	if r.code != 1 || !strings.Contains(r.err, "turn limit") || len(srv.Requests()) != 4 {
		t.Errorf("exit %d requests %d: %s", r.code, len(srv.Requests()), r.err)
	}
}

func TestMalformedToolCall(t *testing.T) {
	serveScenario(t, "malformed-tool")
	r := gohelp(t, "", nil, "ask", "-no-tools", "go")
	if r.code != 1 || !strings.Contains(r.err, "not valid JSON") {
		t.Errorf("exit %d: %s", r.code, r.err)
	}
}

func TestNoToolsMeansNoToolsOnOffer(t *testing.T) {
	srv := serve(t, fake.Scenario{Turns: []fake.Turn{fake.Say("just words")}})
	r := gohelp(t, "", nil, "ask", "-no-tools", "hi")
	q, _ := srv.Requests()[0].Parsed()
	if r.code != 0 || len(q.Tools) != 0 {
		t.Errorf("exit %d tools %v", r.code, q.ToolNames())
	}
	srv = serve(t, fake.Scenario{Turns: []fake.Turn{fake.Say("with tools")}})
	gohelp(t, "", nil, "ask", "-C", testutil.CopyBlog(t), "hi")
	q, _ = srv.Requests()[0].Parsed()
	if got := strings.Join(q.ToolNames(), ","); got != "list_files,read_file,edit_file,run" {
		t.Errorf("tools on offer: %s", got)
	}
}

// ---- Ctrl-C and the conversation

func TestCtrlCStopsTheAnswer(t *testing.T) {
	serve(t, fake.Scenario{Turns: []fake.Turn{fake.Say("one two three four five six seven eight nine ten").With(fake.Fault{Kind: "slow", Seconds: 5})}})
	sigs := make(chan os.Signal, 1)
	time.AfterFunc(800*time.Millisecond, func() { sigs <- os.Interrupt })
	start := time.Now()
	r := gohelp(t, "", sigs, "ask", "-no-tools", "hi")
	if r.code != 130 || time.Since(start) > 3*time.Second || !strings.Contains(r.err, "stopped by Ctrl-C") {
		t.Errorf("exit %d after %v: %s", r.code, time.Since(start), r.err)
	}
}

func TestChatKeepsTheConversationAndSurvivesCtrlC(t *testing.T) {
	three := 3
	srv := serve(t, fake.Scenario{Turns: []fake.Turn{
		fake.Say("first answer"),
		{Text: "second answer", Expect: &fake.Expect{Messages: &three}},
		fake.Say("a long answer that will be interrupted, word by word, slowly").With(fake.Fault{Kind: "slow", Seconds: 6}),
		fake.Say("fourth answer"),
	}})
	sigs := make(chan os.Signal, 1)
	// Ctrl-C arrives while the third answer is being written; the fourth question is already waiting.
	input := "hello\nand again\n/cost\nthe slow one\nafter the interruption\n/quit\n"
	time.AfterFunc(1200*time.Millisecond, func() { sigs <- os.Interrupt })
	r := gohelp(t, input, sigs, "chat", "-no-tools")
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.err)
	}
	for _, want := range []string{"first answer", "second answer", "fourth answer"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("out lacks %q:\n%s", want, r.out)
		}
	}
	if !strings.Contains(r.err, "stopped by Ctrl-C") {
		t.Errorf("err: %s", r.err)
	}
	if !strings.Contains(r.out, "$0.") {
		t.Errorf("/cost printed nothing useful:\n%s", r.out)
	}
	// The interrupted question left no trace in the history: the fourth request has q1 a1 q2 a2 q4 = 5 messages.
	reqs := srv.Requests()
	if len(reqs) != 4 {
		t.Fatalf("%d requests", len(reqs))
	}
	q, _ := reqs[3].Parsed()
	if len(q.Messages) != 5 {
		t.Errorf("the fourth request has %d messages, want 5 (q, a, q, a, and the new q)", len(q.Messages))
	}
}

func fakeSay(text string) fake.Scenario {
	return fake.Scenario{Turns: []fake.Turn{fake.Say(text)}, RepeatLast: true}
}
