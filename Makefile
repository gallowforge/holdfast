# make            build the page, then the binary with the page inside (bin/holdfast)
# make verify     everything CI runs, in the same order
# make test       the Go tests with the race detector, and the page's typecheck and tests
# make release    static binaries for Linux and macOS in dist/, the MCP bundle that holds them, and their checksums
# make registry   ask the MCP Registry whether it would accept server.json (needs the network)
# make pages      the live demo as a static site in pages/ (the engine as WebAssembly)
# make shots      the README's pictures, captured from the running demo
# make vuln       known vulnerabilities in the Go code and in the page's packages (needs the network)
# make mutation   the mutation run: small changes to the code under internal/, each of which a test must notice
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)
TARGETS := linux/amd64 linux/arm64 darwin/arm64 darwin/amd64
GREMLINS := github.com/go-gremlins/gremlins/cmd/gremlins@v0.10.1
# The share of mutants the tests must kill, in percent. The run fails below it.
MUTATION_FLOOR ?= 95
# The packages it changes, and the one mutant to run when it should not be all of them.
MUTATION_SCOPE ?= ./internal
MUTANT ?=
export CGO_ENABLED = 0

.PHONY: all ui build test verify page-test fmt vet race cross sealed e2e leaks vuln pages \
	release binaries bundle sums bundle-test registry shots mutation sandbox
.NOTPARALLEL:

all: build

ui:
	cd web && npm ci --no-audit --no-fund && npm run build

build: ui
	go build -trimpath -ldflags '$(LDFLAGS)' -o bin/holdfast ./cmd/holdfast

test: vet race page-test

# Each target below is one step of .github/workflows/ci.yml, and verify is all
# of them in CI's order. What CI adds is the Go tests on macOS and on the
# oldest Go that go.mod allows.
verify: build page-test fmt vet race cross sealed e2e release bundle-test registry pages leaks sandbox
	@echo "verify: every check passed"

page-test:
	cd web && npm run typecheck && npm test

fmt:
	@test -z "$$(gofmt -l .)" || { echo "gofmt would change:"; gofmt -l .; exit 1; }

vet:
	go vet ./...

race:
	CGO_ENABLED=1 go test -race -count=1 ./...    # the race detector needs cgo; builds stay static

cross:
	set -e; for t in $(TARGETS); do \
		GOOS=$${t%/*} GOARCH=$${t#*/} go build -trimpath -o /dev/null ./cmd/holdfast; \
	done

# The page inside the binary must carry none of the live demo's loader.
sealed:
	@test -f internal/web/dist/index.html || { echo "the page is not built: run make build"; exit 1; }
	@if grep -rqE 'holdfastDemo|holdfast\.wasm|wasm_exec' internal/web/dist; then \
		echo "the embedded page includes the demo's loader"; exit 1; \
	fi

# The binary that ships, driven from outside: the command line, the MCP server and the ledger.
e2e:
	@test -x bin/holdfast || { echo "there is no bin/holdfast: run make build"; exit 1; }
	HOLDFAST_BIN="$(CURDIR)/bin/holdfast" go test -count=1 ./e2e

# CI scans the whole history in a container; here the scan runs when gitleaks is installed.
leaks:
	@if command -v gitleaks >/dev/null; then gitleaks git --no-banner --redact .; \
	else echo "gitleaks is not installed: skipped here, CI runs it"; fi

vuln:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...
	cd web && npm audit

# Shows that a changed step cannot get out of the sandbox `make mutation` runs in. Status 77: no sandbox can be made
# on this machine, so there is nothing to test, and `make mutation` refuses to start.
sandbox:
	@scripts/mutation-sandbox-test.sh || test $$? -eq 77

# Gremlins changes one small thing in the code under internal/ (a < into a <=,
# an && into an ||), runs the tests that reach that line, and does so for every
# such change it can make. A change no test notices is a gap in the tests.
# docs/mutation-testing.md has the last result and every change that is left.
# The tool is built into .mutation/ at a fixed version and is not a dependency
# of the module.
#
# A change can turn a loop that ends into one that does not, so every run of
# the tests is held: to two minutes at most, and to 2 GB of memory, with Go's
# own collector told to stay under 1 GiB. A change that is cut off that way is
# listed as timed out or as errored, never as killed.
# A changed step can delete files, so Gremlins only ever runs through scripts/mutation-sandbox.sh.
mutation:
	@scripts/mutation-sandbox.sh true  # refuses here, before anything is installed
	GOBIN="$(CURDIR)/.mutation/bin" go install $(GREMLINS)
	scripts/mutation-sandbox.sh --read .mutation/bin --read "$$(go env GOROOT)" --read "$$(go env GOMODCACHE)" \
		env PATH="$$(go env GOROOT)/bin:$$PATH" GOMODCACHE="$$(go env GOMODCACHE)" CGO_ENABLED="$$(go env CGO_ENABLED)" \
		GOPROXY=off GOFLAGS=-buildvcs=false GOMEMLIMIT=1GiB nice -n 10 .mutation/bin/gremlins unleash --workers 3 \
		--timeout-coefficient 5 --timeout-max 2m --test-memory-limit 2G \
		$(if $(MUTANT),--mutant '$(MUTANT)',--threshold-efficacy $(MUTATION_FLOOR) --output .mutation/mutation.json) $(MUTATION_SCOPE)

# The page on its own, with the engine compiled for the browser where the
# server would be. wasm_exec.js is Go's loader and has to come from the Go
# that built the engine.
pages:
	cd web && npm ci --no-audit --no-fund && npm run build:pages
	GOOS=js GOARCH=wasm go build -trimpath -ldflags '$(LDFLAGS)' -o pages/holdfast.wasm ./cmd/holdfast-wasm
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" pages/wasm_exec.js
	cp docs/readme/social.png pages/social.png

# What a release publishes: the binaries, the bundle built from them, and the
# checksums of both.
release: binaries bundle sums

binaries: ui
	mkdir -p dist
	set -e; for t in $(TARGETS); do \
		GOOS=$${t%/*} GOARCH=$${t#*/} go build -trimpath -ldflags '$(LDFLAGS)' -o dist/holdfast-$${t%/*}-$${t#*/} ./cmd/holdfast; \
	done

# The MCP bundle is one file an MCP client installs the server from: the four
# binaries and a script that starts the one for the machine it is on. Beside
# it goes dist/server.json, the entry for the MCP Registry: the server.json of
# this repository with the bundle's checksum, which exists only now.
bundle:
	go run ./tools/bundle -dist dist

sums:
	cd dist && { if command -v sha256sum >/dev/null; then sha256sum holdfast-* holdfast.mcpb; else shasum -a 256 holdfast-* holdfast.mcpb; fi; } > SHA256SUMS

# The bundle in dist, unpacked and started the way an MCP client does it.
bundle-test:
	@test -f dist/holdfast.mcpb || { echo "there is no dist/holdfast.mcpb: run make release"; exit 1; }
	HOLDFAST_BUNDLE="$(CURDIR)/dist/holdfast.mcpb" go test -count=1 -run TestAClientInstallsTheBundle ./e2e

# The registry checks server.json, and dist/server.json when there is one,
# against its published schema and its own rules. Nothing is published. If
# the registry cannot be reached, this says so and does not fail.
registry:
	go run ./tools/bundle -validate

shots: pages
	cd docs/readme/src && npm ci --no-audit --no-fund && node shots.cjs ../../../pages
