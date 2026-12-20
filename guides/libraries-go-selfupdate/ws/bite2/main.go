package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/creativeprojects/go-selfupdate"

	"example.com/mytool/fakehub"
)

func main() {
	ctx := context.Background()
	name := fmt.Sprintf("mytool_%s_%s", runtime.GOOS, runtime.GOARCH)

	// What the maintainer built and checksummed...
	built := []byte("the binary we built\n")
	// ...and what is sitting in the release now: someone swapped the file.
	swapped := []byte("not the binary we built\n")

	hub := fakehub.Start("acme", "mytool", []fakehub.Release{{
		Tag: "v1.1.0",
		Assets: []fakehub.Asset{
			{Name: name, Body: swapped},
			{Name: "checksums.txt", Body: []byte(fakehub.Sum(name, built))},
		},
	}})
	defer hub.Close()
	repo := selfupdate.ParseSlug("acme/mytool")
	source, err := selfupdate.NewGitHubSource(selfupdate.GitHubConfig{EnterpriseBaseURL: hub.URL + "/api/v3/"})
	if err != nil {
		panic(err)
	}

	dir, err := os.MkdirTemp("", "mytool")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	target := filepath.Join(dir, "mytool")

	try := func(label string, cfg selfupdate.Config) {
		os.WriteFile(target, []byte("version 1.0.0\n"), 0o755)
		cfg.Source = source
		updater, err := selfupdate.NewUpdater(cfg)
		if err != nil {
			panic(err)
		}
		rel, found, err := updater.DetectLatest(ctx, repo)
		if err != nil || !found {
			panic(fmt.Sprint("detect: ", found, err))
		}
		err = updater.UpdateTo(ctx, rel, target)
		now, _ := os.ReadFile(target)
		fmt.Printf("%s\n  UpdateTo error: %v\n  file now says: %q\n\n", label, err, now)
	}

	try("no validator (the default):", selfupdate.Config{})
	try("with a ChecksumValidator:", selfupdate.Config{Validator: &selfupdate.ChecksumValidator{UniqueFilename: "checksums.txt"}})
}
