MODULE  := github.com/mike503/borgeous
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
# Strip leading v from semver tags for artifact names / embedded version.
VERSION_STRIPPED := $(patsubst v%,%,$(VERSION))
GOOS    ?= $(shell go env GOOS)
GOARCH  ?= $(shell go env GOARCH)
BIN     := bin/borgeous
DISTDIR := dist
DISTBIN := $(DISTDIR)/borgeous-$(VERSION_STRIPPED)-$(GOOS)-$(GOARCH)
LDFLAGS := -s -w -X $(MODULE)/internal/cli.Version=$(VERSION_STRIPPED)

.PHONY: all build test vet fmt tidy smoke dist clean install

all: test build

build:
	CGO_ENABLED=0 go build -ldflags='$(LDFLAGS)' -o $(BIN) ./cmd/borgeous

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './.git/*')

tidy:
	go mod tidy

# Build + run version/validate against the example config (needs a temp passphrase).
smoke: build
	@tmpdir=$$(mktemp -d) && \
	trap 'rm -rf "$$tmpdir"' EXIT && \
	cp config.example.yml "$$tmpdir/config.yml" && \
	printf 'ci-smoke-passphrase\n' > "$$tmpdir/passphrase" && \
	$(BIN) version && \
	$(BIN) validate --config "$$tmpdir/config.yml" && \
	$(BIN) help >/dev/null

dist:
	@mkdir -p $(DISTDIR)
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build -ldflags='$(LDFLAGS)' -o $(DISTBIN) ./cmd/borgeous
	cd $(DISTDIR) && sha256sum "$$(basename $(DISTBIN))" > "$$(basename $(DISTBIN)).sha256"
	@ls -l $(DISTBIN) $(DISTBIN).sha256

clean:
	rm -rf bin/ $(DISTDIR)/

install: build
	install -m 755 $(BIN) $${GOBIN:-$$HOME/go/bin}/borgeous
