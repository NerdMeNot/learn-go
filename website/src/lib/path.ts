// The order a newcomer reads the site in. The home page's path and its "Start here" link read
// from here. A page appears on the path once it exists in src/content/docs/.
export const START = [
  { href: '/start/why-go/', note: "What Go's great at, what it'll cost you, and who's using it. Already sold? Skip it." },
  { href: '/start/how-go-thinks/', note: "The handful of ideas that make the rest of Go stop looking strange." },
  { href: '/start/first-project/', note: 'Install it and build something small: `go mod init`, `go run`, `go build`, `go vet`, `gofmt` and `go test`, all in one sitting.' },
  { href: '/start/modules/', note: "How you use other people's code: go.mod and go.sum, `go get`, versions, `go mod tidy` and `govulncheck`." },
] as const
