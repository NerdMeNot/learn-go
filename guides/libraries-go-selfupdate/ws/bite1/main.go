package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/creativeprojects/go-selfupdate"

	"example.com/mytool/fakehub"
)

func main() {
	// A release whose asset is named the way `uname -m` says, not the way Go does.
	hub := fakehub.Start("acme", "mytool", []fakehub.Release{
		{Tag: "v1.1.0", Assets: []fakehub.Asset{{Name: "mytool_linux_x86_64", Body: []byte("new")}}},
	})
	defer hub.Close()
	ctx := context.Background()
	repo := selfupdate.ParseSlug("acme/mytool")

	source, err := selfupdate.NewGitHubSource(selfupdate.GitHubConfig{EnterpriseBaseURL: hub.URL + "/api/v3/"})
	if err != nil {
		panic(err)
	}
	updater, err := selfupdate.NewUpdater(selfupdate.Config{Source: source})
	if err != nil {
		panic(err)
	}

	rel, found, err := updater.DetectLatest(ctx, repo)
	fmt.Printf("default: release=%v found=%v err=%v\n", rel, found, err)

	// The library does log why, but only if you give it somewhere to write.
	fmt.Println("\nsame call with a logger:")
	selfupdate.SetLogger(log.New(os.Stdout, "  selfupdate: ", 0))
	updater.DetectLatest(ctx, repo)
	selfupdate.SetLogger(quiet{})

	// A filter says which asset you mean, whatever it is called.
	updater, err = selfupdate.NewUpdater(selfupdate.Config{Source: source, Filters: []string{`linux_x86_64$`}})
	if err != nil {
		panic(err)
	}
	rel, found, err = updater.DetectLatest(ctx, repo)
	if err != nil || !found {
		panic("filter did not match")
	}
	fmt.Printf("\nwith a filter: version=%s asset=%s\n", rel.Version(), rel.AssetName)
}

type quiet struct{}

func (quiet) Print(...any)          {}
func (quiet) Printf(string, ...any) {}
