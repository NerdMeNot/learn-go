// Package tools has the tools gohelp offers the model: look at the project's files, change one, run a command.
//
// Every argument is something a model typed, and a model can be talked into typing odd things by whatever
// text it has read. So every tool treats its input as hostile: files are opened through an os.Root, and
// commands run with a timeout in a process group of their own.
package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"gohelp/internal/agent"
)

// New returns the standard tools for a project folder: list_files, read_file, edit_file, run.
// The caller owns root and closes it.
func New(root *os.Root, dir string, cmd RunOptions) []agent.Tool {
	return []agent.Tool{ListFiles{root}, ReadFile{root}, EditFile{root}, Run{Dir: dir, RunOptions: cmd}}
}

func schema(properties map[string]string, required ...string) json.RawMessage {
	props := map[string]any{}
	for name, desc := range properties {
		props[name] = map[string]any{"type": "string", "description": desc}
	}
	b, _ := json.Marshal(map[string]any{
		"type":                 "object",
		"properties":           props,
		"required":             required,
		"additionalProperties": false,
	})
	return b
}

// decode reads a tool's input into v, and says what is wrong in words the model can act on.
func decode(input json.RawMessage, v any) error {
	if len(input) == 0 {
		input = json.RawMessage(`{}`)
	}
	if err := json.Unmarshal(input, v); err != nil {
		return fmt.Errorf("the input is not what this tool takes: %v", err)
	}
	return nil
}

// ---- list_files

// ListFiles lists the files of the project. It goes through an os.Root, so it cannot list anything
// outside it, symlinks included.
type ListFiles struct{ Root *os.Root }

func (ListFiles) Name() string { return "list_files" }
func (ListFiles) Description() string {
	return "List the files and folders in a folder of the project, one level at a time. Folders end in a slash. " +
		"Use it to find out what is in the project before reading files. Hidden files are not shown."
}
func (ListFiles) Schema() json.RawMessage {
	return schema(map[string]string{"path": "The folder to list, relative to the project. Defaults to the project root."})
}
func (l ListFiles) Describe(in json.RawMessage) string {
	var a struct{ Path string }
	decode(in, &a)
	if a.Path == "" {
		return "."
	}
	return a.Path
}

func (l ListFiles) Run(ctx context.Context, in json.RawMessage) (string, error) {
	var a struct {
		Path string `json:"path"`
	}
	if err := decode(in, &a); err != nil {
		return "", err
	}
	if a.Path == "" {
		a.Path = "."
	}
	f, err := l.Root.Open(a.Path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	ents, err := f.ReadDir(-1)
	if err != nil {
		return "", err
	}
	sort.Slice(ents, func(i, j int) bool { return ents[i].Name() < ents[j].Name() })
	var b strings.Builder
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		b.WriteString(e.Name())
		if e.IsDir() {
			b.WriteByte('/')
		}
		b.WriteByte('\n')
	}
	if b.Len() == 0 {
		return "(empty)\n", nil
	}
	return b.String(), nil
}

// ---- read_file

// ReadFile reads one file of the project.
type ReadFile struct{ Root *os.Root }

func (ReadFile) Name() string { return "read_file" }
func (ReadFile) Description() string {
	return "Read a file of the project and return its contents. Paths are relative to the project folder; " +
		"files outside it cannot be read."
}
func (ReadFile) Schema() json.RawMessage {
	return schema(map[string]string{"path": "The file to read, relative to the project, for example comments.go or internal/db/db.go."}, "path")
}
func (ReadFile) Describe(in json.RawMessage) string {
	var a struct{ Path string }
	decode(in, &a)
	return a.Path
}

// maxRead is the biggest file read_file will open. Anything bigger is not something to put in a prompt.
const maxRead = 2 << 20

func (r ReadFile) Run(ctx context.Context, in json.RawMessage) (string, error) {
	var a struct {
		Path string `json:"path"`
	}
	if err := decode(in, &a); err != nil {
		return "", err
	}
	if a.Path == "" {
		return "", errors.New("path is required")
	}
	f, err := r.Root.Open(a.Path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", fmt.Errorf("%s is a folder: use list_files", a.Path)
	}
	if info.Size() > maxRead {
		return "", fmt.Errorf("%s is %d bytes, more than the %d this tool will read", a.Path, info.Size(), maxRead)
	}
	b, err := io.ReadAll(io.LimitReader(f, maxRead))
	return string(b), err
}

// ---- edit_file

// EditFile is find and replace in one file of the project. Because it implements agent.Previewer, the
// agent asks before it runs.
type EditFile struct{ Root *os.Root }

func (EditFile) Name() string { return "edit_file" }
func (EditFile) Description() string {
	return "Replace old_text with new_text in a file of the project. old_text must appear in the file exactly once, " +
		"so include enough surrounding lines to be unambiguous. The change is shown to the user, who may refuse it."
}
func (EditFile) Schema() json.RawMessage {
	return schema(map[string]string{
		"path":     "The file to change, relative to the project.",
		"old_text": "The exact text to replace. It must occur exactly once.",
		"new_text": "What to put there instead.",
	}, "path", "old_text", "new_text")
}
func (EditFile) Describe(in json.RawMessage) string {
	var a struct{ Path string }
	decode(in, &a)
	return a.Path
}

type editArgs struct {
	Path    string `json:"path"`
	OldText string `json:"old_text"`
	NewText string `json:"new_text"`
}

func (e EditFile) check(in json.RawMessage) (editArgs, string, error) {
	var a editArgs
	if err := decode(in, &a); err != nil {
		return a, "", err
	}
	if a.Path == "" || a.OldText == "" {
		return a, "", errors.New("path and old_text are required")
	}
	data, err := e.Root.ReadFile(a.Path)
	if err != nil {
		return a, "", err
	}
	if n := strings.Count(string(data), a.OldText); n != 1 {
		return a, "", fmt.Errorf("old_text appears %d times in %s, it has to appear exactly once", n, a.Path)
	}
	return a, string(data), nil
}

// Preview shows the change as a diff, before anything is written. A change that cannot be made (the
// text is not there, or is there twice) fails here, so the person is never asked about it.
func (e EditFile) Preview(in json.RawMessage) (string, error) {
	a, _, err := e.check(in)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, line := range strings.Split(a.OldText, "\n") {
		b.WriteString("    - " + line + "\n")
	}
	for _, line := range strings.Split(a.NewText, "\n") {
		b.WriteString("    + " + line + "\n")
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

func (e EditFile) Run(ctx context.Context, in json.RawMessage) (string, error) {
	a, data, err := e.check(in)
	if err != nil {
		return "", err
	}
	text := strings.Replace(data, a.OldText, a.NewText, 1)
	if err := e.Root.WriteFile(a.Path, []byte(text), 0o644); err != nil {
		return "", err
	}
	return "edited " + a.Path, nil
}
