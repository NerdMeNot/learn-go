package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// RunOptions tunes the run tool.
type RunOptions struct {
	// Timeout is how long a command may run. Default 60s.
	Timeout time.Duration
	// Env, if set, is the whole environment of the command. If nil, the environment of this program
	// is used with anything that looks like a secret removed (see Scrub).
	Env []string
}

// Run runs a shell command in the project folder. It implements agent.Previewer, so the agent asks
// before it runs. This is the dangerous tool: os.Root keeps the file tools inside the folder, and it has
// no opinion about `cat`, which is another program opening its own files. Asking first, a timeout, and
// running the whole thing somewhere that holds nothing you would miss are the defences.
type Run struct {
	Dir string // the project folder, as a path (os.Root has no way to give a command a working directory)
	RunOptions
}

func (Run) Name() string { return "run" }
func (Run) Description() string {
	return "Run a shell command in the project folder and return what it prints (stdout and stderr together). " +
		"Use it to run the tests (go test ./...), or to look at things the other tools cannot. " +
		"The user is asked before every command. A command that is still running after the time limit is killed."
}
func (Run) Schema() json.RawMessage {
	return schema(map[string]string{"command": "The command line, run with sh -c in the project folder."}, "command")
}
func (Run) Describe(in json.RawMessage) string {
	var a struct{ Command string }
	decode(in, &a)
	return a.Command
}
func (Run) Preview(in json.RawMessage) (string, error) {
	var a struct {
		Command string `json:"command"`
	}
	if err := decode(in, &a); err != nil {
		return "", err
	}
	if strings.TrimSpace(a.Command) == "" {
		return "", errors.New("command is required")
	}
	return a.Command, nil
}

func (r Run) Run(ctx context.Context, in json.RawMessage) (string, error) {
	var a struct {
		Command string `json:"command"`
	}
	if err := decode(in, &a); err != nil {
		return "", err
	}
	timeout := r.Timeout
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "sh", "-c", a.Command)
	cmd.Dir = r.Dir
	cmd.Env = r.Env
	if cmd.Env == nil {
		cmd.Env = Scrub(os.Environ())
	}
	// Put sh in a process group of its own. Whatever it starts joins the group.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	// When time is up (or Ctrl-C comes), kill the group. A negative pid means "everyone in it". Killing only
	// sh would leave `tail` and `grep` running, still holding the pipe CombinedOutput is waiting on.
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	// And if something escaped the group and is still holding the pipe, stop waiting for it.
	cmd.WaitDelay = time.Second

	out := &headTail{head: 64 << 10, tail: 64 << 10} // a command that prints for ten seconds must not fill our memory
	cmd.Stdout, cmd.Stderr = out, out
	err := cmd.Run()
	switch {
	case ctx.Err() == context.DeadlineExceeded:
		err = fmt.Errorf("killed: it was still running after %s", timeout)
	case ctx.Err() != nil:
		err = context.Cause(ctx)
	}
	return out.String(), err
}

// Scrub removes from an environment the variables that look like credentials. The model can ask to run
// `env`, and then it has read your key. Nothing a command needs to build or test a Go project is called that.
func Scrub(env []string) []string {
	var out []string
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		up := strings.ToUpper(name)
		if strings.HasPrefix(up, "ANTHROPIC_") || strings.HasPrefix(up, "VOYAGE_") ||
			strings.HasSuffix(up, "_KEY") || strings.HasSuffix(up, "_TOKEN") ||
			strings.HasSuffix(up, "_SECRET") || strings.HasSuffix(up, "_PASSWORD") || up == "GOHELP_PG" {
			continue
		}
		out = append(out, kv)
	}
	return out
}

// headTail keeps the first and the last bytes written to it, and counts the rest. A command can print
// gigabytes in ten seconds; a bytes.Buffer would keep them all.
type headTail struct {
	head, tail int
	first      bytes.Buffer
	last       []byte // the most recent bytes, at most tail
	dropped    int
}

func (h *headTail) Write(p []byte) (int, error) {
	n := len(p)
	if room := h.head - h.first.Len(); room > 0 {
		k := min(room, len(p))
		h.first.Write(p[:k])
		p = p[k:]
	}
	if len(p) > 0 {
		h.last = append(h.last, p...)
		if over := len(h.last) - h.tail; over > 0 {
			h.dropped += over
			h.last = append(h.last[:0], h.last[over:]...)
		}
	}
	return n, nil
}

func (h *headTail) String() string {
	if h.dropped == 0 {
		return h.first.String() + string(h.last)
	}
	return fmt.Sprintf("%s\n[... %d bytes of output not kept ...]\n%s", h.first.String(), h.dropped, h.last)
}
