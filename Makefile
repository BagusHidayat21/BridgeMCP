GO      ?= go
VERSION ?= 0.2.0
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS  = -s -w -X bridgemcp/internal/version.Version=$(VERSION) -X bridgemcp/internal/version.Commit=$(COMMIT) -X bridgemcp/internal/version.BuildDate=$(DATE)

.PHONY: build-ui build build-headless vet test build-all clean

build-ui:
	pnpm --dir web build

build:
	CGO_ENABLED=0 $(GO) build -ldflags="$(LDFLAGS)" -o bridgemcp ./cmd/bridgemcp

build-headless:
	CGO_ENABLED=0 $(GO) build -tags headless -ldflags="$(LDFLAGS)" -o bridgemcp ./cmd/bridgemcp

vet:
	$(GO) vet ./...

test:
	$(GO) test -race -count=1 ./...

build-all:
	mkdir -p dist/go
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 $(GO) build -ldflags="$(LDFLAGS)" -o dist/go/bridgemcp-linux-amd64 ./cmd/bridgemcp
	CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 $(GO) build -ldflags="$(LDFLAGS)" -o dist/go/bridgemcp-linux-arm64 ./cmd/bridgemcp
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build -ldflags="$(LDFLAGS)" -o dist/go/bridgemcp-windows-amd64.exe ./cmd/bridgemcp
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 $(GO) build -ldflags="$(LDFLAGS)" -o dist/go/bridgemcp-windows-arm64.exe ./cmd/bridgemcp
	CGO_ENABLED=0 GOOS=darwin  GOARCH=amd64 $(GO) build -ldflags="$(LDFLAGS)" -o dist/go/bridgemcp-darwin-amd64 ./cmd/bridgemcp
	CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 $(GO) build -ldflags="$(LDFLAGS)" -o dist/go/bridgemcp-darwin-arm64 ./cmd/bridgemcp

clean:
	rm -rf bridgemcp bridgemcp.exe dist/go
