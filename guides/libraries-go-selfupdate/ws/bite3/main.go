package main

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/creativeprojects/go-selfupdate"

	"example.com/mytool/fakehub"
)

func main() {
	name := fmt.Sprintf("mytool_%s_%s", runtime.GOOS, runtime.GOARCH)
	hub := fakehub.Start("acme", "mytool", []fakehub.Release{
		{Tag: "v1.1.0", Assets: []fakehub.Asset{{Name: name, Body: []byte("#!/bin/sh\n")}}},
	})
	defer hub.Close()

	source, err := selfupdate.NewGitHubSource(selfupdate.GitHubConfig{EnterpriseBaseURL: hub.URL + "/api/v3/"})
	if err != nil {
		panic(err)
	}
	updater, err := selfupdate.NewUpdater(selfupdate.Config{Source: source})
	if err != nil {
		panic(err)
	}

	before, err := selfupdate.ExecutablePath()
	if err != nil {
		panic(err)
	}
	fmt.Println("before the update:", filepath.Base(before))

	_, err = updater.UpdateSelf(context.Background(), "1.0.0", selfupdate.ParseSlug("acme/mytool"))
	if err != nil {
		panic(err)
	}

	after, err := selfupdate.ExecutablePath()
	if err != nil {
		// the error names a temp folder that changes every run
		fmt.Println("after the update: error:", strings.ReplaceAll(err.Error(), filepath.Dir(before), "<dir>"))
		return
	}
	fmt.Println("after the update:", filepath.Base(after))
}
