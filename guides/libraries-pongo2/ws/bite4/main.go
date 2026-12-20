package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/flosch/pongo2/v8"
)

func main() {
	dir, err := os.MkdirTemp("", "site")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	templates := filepath.Join(dir, "templates")
	if err := os.Mkdir(templates, 0o755); err != nil {
		log.Fatal(err)
	}
	write(filepath.Join(templates, "page.html"), "<main>{% include section %}</main>\n")
	write(filepath.Join(templates, "about.html"), "About us.\n")
	write(filepath.Join(dir, "secret.txt"), "database password: hunter2\n")

	// The section name comes from the request, as in /page?section=about.
	for _, section := range []string{"about.html", "../secret.txt"} {
		fmt.Printf("section=%q\n", section)

		loose := pongo2.NewSet("loose", pongo2.MustNewLocalFileSystemLoader(templates))
		fmt.Print("  LocalFilesystemLoader: ", render(loose, section))

		root, err := os.OpenRoot(templates)
		if err != nil {
			log.Fatal(err)
		}
		confined := pongo2.NewSet("confined", pongo2.NewFSLoader(root.FS()))
		fmt.Print("  os.Root loader:        ", render(confined, section))
		root.Close()
	}
}

func write(path, text string) {
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		log.Fatal(err)
	}
}

func render(set *pongo2.TemplateSet, section string) string {
	tpl, err := set.FromFile("page.html")
	if err != nil {
		return "compile error: " + err.Error() + "\n"
	}
	out, err := tpl.Execute(pongo2.Context{"section": section})
	if err != nil {
		return "render error: " + err.Error() + "\n"
	}
	return out
}
