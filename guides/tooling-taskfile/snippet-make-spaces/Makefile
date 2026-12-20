# The same tasks as Taskfile.yml, for GNU Make.
BIN := bin/greet
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
GO_FILES := $(wildcard *.go) go.mod go.sum

.PHONY: build generate test test-race fmt lint vuln ci clean

build: $(BIN)

$(BIN): level_string.go $(GO_FILES)
    go build -ldflags "-X main.version=$(VERSION)" -o $(BIN) .

generate: level_string.go

level_string.go: greet.go
    go generate ./...

test:
    go test ./...

test-race: export CGO_ENABLED = 1
test-race:
    go test -race ./...

fmt:
    test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)

lint:
    go vet ./...
    go tool staticcheck ./...

vuln:
    go tool govulncheck ./...

ci: fmt lint test vuln
    $(MAKE) build

clean:
    rm -rf bin .task
