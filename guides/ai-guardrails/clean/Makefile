# `make check` is the one command. Run it before you say you're done.
GOLANGCI_LINT_VERSION := v2.16.0

.PHONY: check fmt vet lint test

check: fmt vet lint test

fmt: # fail if any file is not gofmt-clean
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "gofmt: the files above need formatting (gofmt -w .)"; exit 1; }

vet: # go vet, then staticcheck (the version is pinned in go.mod)
	go vet ./...
	go tool staticcheck ./...

lint: # golangci-lint, the version pinned above, with .golangci.yml
	@golangci-lint version | grep -q "has version $(patsubst v%,%,$(GOLANGCI_LINT_VERSION)) " || { echo "need golangci-lint $(GOLANGCI_LINT_VERSION)"; exit 1; }
	golangci-lint run

test: # race detector on, tests in a random order (the seed is printed)
	CGO_ENABLED=1 go test -race -shuffle=on ./...
