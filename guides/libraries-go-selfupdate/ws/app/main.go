package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/creativeprojects/go-selfupdate"

	"example.com/mytool/fakehub"
)

// version is what this binary says it is. Real tools set it with
// -ldflags "-X main.version=1.0.0" when they build.
var version = "1.0.0"

func main() {
	fmt.Println("mytool", version)

	// The stand-in for GitHub. A real tool skips all of this and just
	// calls selfupdate.UpdateSelf(ctx, version, selfupdate.ParseSlug("you/mytool")).
	assetName := fmt.Sprintf("mytool_%s_%s", runtime.GOOS, runtime.GOARCH)
	hub := fakehub.Start("acme", "mytool", []fakehub.Release{
		{Tag: "v1.0.0", Assets: []fakehub.Asset{{Name: assetName, Body: []byte("old")}}},
		{Tag: "v1.1.0", Assets: []fakehub.Asset{{Name: assetName, Body: []byte("#!/bin/sh\necho 'mytool 1.1.0 (the new file)'\n")}}},
	})
	defer hub.Close()

	source, err := selfupdate.NewGitHubSource(selfupdate.GitHubConfig{EnterpriseBaseURL: hub.URL + "/api/v3/"})
	check(err)
	updater, err := selfupdate.NewUpdater(selfupdate.Config{Source: source})
	check(err)

	// Ask for our own path now. After the update, Linux reports a different one.
	exe, err := selfupdate.ExecutablePath()
	check(err)

	rel, err := updater.UpdateSelf(context.Background(), version, selfupdate.ParseSlug("acme/mytool"))
	check(err)
	fmt.Println("latest release:", rel.Version(), "from asset", rel.AssetName)

	// The file we are running from has been replaced. Run it again.
	out, err := exec.Command(exe).CombinedOutput()
	check(err)
	fmt.Printf("running the same path again: %s", out)
}

func check(err error) {
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
