# Contributing to Holdfast

Holdfast is a memory for coding agents in which every fact carries a check that proves it: one static Go binary that is a command line, an MCP server and a ledger to read in a browser.

## What is welcome, and what is not

Welcome:

- A new kind of check, or a sharper answer from one that exists.
- The setup for an agent that [docs/agents.md](docs/agents.md) does not cover yet.
- A fix for a bug, with the test that shows it.
- A correction to the documents: every session they show is the output of a real run, so a line that no longer matches the tool is a bug.

Not taken, because it would undo something the project promises:

- **A dependency.** `go.mod` requires nothing, and the binary is static. The page is built with Node, and nothing of Node reaches the binary.
- **A model, embeddings, telemetry, an account or a server to sync with.** Recall matches words, so the same question always gets the same answer, and the only network traffic is the checks a person stored.
- **Anything that lets the agent's tools widen the policy, approve it or vouch for a note.** Those are a person's to do. [SECURITY.md](SECURITY.md) has the model.
- **A check that goes through a shell.** A check is parsed into a structure when it is stored, and a command is run directly.
- **Demo data that could be taken for real.** The demo's project, hosts and people are made up, and obviously so.

If you are not sure whether an idea fits, open an issue before you write it.

## What you need

- Linux or macOS. The store locks its files in a way that is specific to Unix.
- Go 1.24 or newer. CI builds with the current stable Go and also runs the tests on 1.24, the oldest that `go.mod` allows.
- Node 22 or newer with npm, for the page. CI uses Node 22.
- `make`, and a C compiler: the race detector needs cgo.
- Optional: `gitleaks` for `make leaks`, and a Chromium for Playwright plus ImageMagick for `make shots`.

Go alone is enough for the Go side: `go test ./...` passes without Node, with one test of the built page skipped.

## Your first change

```bash
git clone https://github.com/gallowforge/holdfast.git && cd holdfast
make                          # the page, then bin/holdfast with the page inside
make test                     # go vet, the Go tests with the race detector, the page's typecheck and tests
bin/holdfast serve --demo     # the ledger on a pretend project, at http://127.0.0.1:7878
```

Then make the change, write the test that fails without it, and run everything CI runs:

```bash
make verify
```

One test, or one package, while you work:

```bash
go test ./internal/engine
go test -run TestNear ./internal/engine
```

## Where things are

| Folder | What it holds |
| --- | --- |
| `cmd/holdfast` | The command line: every subcommand, and what it prints. |
| `cmd/holdfast-wasm` | The entry point of the live demo, where the engine runs in a browser tab. |
| `internal/fact` | A fact, a check and a piece of evidence. The check grammar and its parser, and the limits on every piece of text. |
| `internal/proof` | Runs one check against a world and says what it saw. |
| `internal/policy` | What a check may touch: the policy file, its parser, and the refusal with the line a person can paste. |
| `internal/world` | Everything a check can look at. `os.go` is the real machine: files through `os.Root`, the network, commands. |
| `internal/sim` | A pretend machine in memory, for the demo and for tests. |
| `internal/store` | The two journals in `.holdfast`, their locking between processes, compaction, and the approval of a policy. |
| `internal/engine` | Holdfast itself: remember, recall, verify, retract, vouch, the ranking of a recall, and the text of every answer. |
| `internal/mcp` | The MCP server over standard input and output, in both forms of the protocol. |
| `internal/api`, `internal/serve`, `internal/web` | The web API, the local HTTP server in front of it, and the built page compiled into the binary. |
| `internal/demo` | The pretend project behind the live demo. |
| `internal/bundle`, `tools/bundle`, `mcpb/` | The MCP bundle a release carries, and the entry for the MCP Registry. |
| `web/` | The page: Preact and TypeScript, built with Vite, with its tests beside the sources. |
| `e2e/` | Scenarios that drive the built binary from outside. |
| `docs/` | [Checks](docs/checks.md), [Policy](docs/policy.md), [Agents](docs/agents.md), [How it works](docs/how-it-works.md), [Mutation testing](docs/mutation-testing.md), and the README's pictures with the script that takes them. |

`bin/`, `dist/`, `pages/` and `internal/web/dist/` are built, and git ignores them.

## How the tests are organised

Nothing here needs root or a container, and the tests open no connection beyond the loopback address. Run them as an ordinary user: three tests skip as root, which can read and write every file.

| Kind | Where | Command |
| --- | --- | --- |
| Go tests | `*_test.go` beside the code they test. A test's name is the sentence it proves. | `make race`, or `go test ./...` without the race detector |
| Regression tests | `review_test.go` and `audit_test.go` in each package: one test for each issue found in review. | the same |
| Fuzz targets | `FuzzParseCheck` and `FuzzSplit` in `internal/fact`, `FuzzServe` and `FuzzReadLine` in `internal/mcp`, `FuzzDo` in `internal/api`. Their seed inputs run as ordinary test cases every time. | `go test -fuzz=FuzzParseCheck -fuzztime=30s ./internal/fact`, one target at a time |
| The page | `web/src/*.test.ts`, run by Vitest, and a typecheck. | `make page-test` |
| End to end | `e2e/`: the command line, the MCP server over a real pipe, the ledger over real HTTP, facts through `git clone`. | `make e2e`, after `make build` |
| The MCP bundle | Unpacked and started the way a client does it. | `make release bundle-test` |
| Mutation testing | Small changes to the code under `internal/`, each of which a test must notice. Tests written for it are in `mutation_test.go`. | `make mutation` |

`make mutation` builds Gremlins v0.10.1 into `.mutation/`, takes about five minutes, and fails when fewer than 95% of the mutants are killed. [docs/mutation-testing.md](docs/mutation-testing.md) has the last result and the reason for every mutant that is left. When a change adds logic, run it, and either kill what survives in your lines or add the reason to that page.

**A changed step can delete files.** The run executes code that nobody has read, with your rights. So it happens in a sandbox, [scripts/mutation-sandbox.sh](scripts/mutation-sandbox.sh): the file system is read-only, `/tmp` and every home folder are private and empty, there is no network, and the one folder it can change is a copy of the clone in `.mutation/tree/`. That needs Linux with bubblewrap installed. Where there is no sandbox, macOS included, `make mutation` refuses to start; run the `mutation` workflow in your fork instead. Do not run Gremlins without the sandbox.

`make registry` asks the MCP Registry whether it would accept `server.json`, and `make vuln` asks for known vulnerabilities. Both need the network, and `make registry` says so and passes when the registry cannot be reached.

## What CI runs

[`ci.yml`](.github/workflows/ci.yml) runs on every push to `main` and on every pull request. Its first job is one Makefile target per step, and `make verify` runs the same targets in the same order:

| Step in CI | Locally |
| --- | --- |
| the page, and the binary with the page inside | `make build` |
| the page's typecheck and tests | `make page-test` |
| gofmt | `make fmt` |
| vet, and the tests with the race detector | `make vet race` |
| every release target compiles | `make cross` |
| the page inside the binary carries no demo code | `make sealed` |
| the binary that ships, end to end | `make e2e` |
| what a release publishes | `make release` |
| the bundle, installed and started as an MCP client does it | `make bundle-test` |
| the MCP Registry would accept `server.json` | `make registry` |
| the live demo builds | `make pages` |

Three more jobs have no target in `make verify`:

- **macOS:** `go vet ./...` and `go test -count=1 ./...` on `macos-latest`, because file locking and path resolution differ there.
- **The oldest Go:** the same two commands on the Go that `go.mod` names. Locally: `GOTOOLCHAIN=go1.24.0 go test -count=1 ./...`.
- **Secrets:** gitleaks over the whole history, in a container. `make leaks` does the same when `gitleaks` is installed, and `make verify` ends with it.

[`mutation.yml`](.github/workflows/mutation.yml) is separate: it runs `make mutation` once a week and when started by hand, never on a push.

## Before a change is merged

- **A test that fails without the change.** For a bug, the test comes first and reproduces it.
- **`make verify` passes,** and the code is formatted with `gofmt`.
- **The documents say what the tool now does.** A change to the check grammar goes into [docs/checks.md](docs/checks.md), and a test fails until the grammar shown in the page matches the engine's. A change to the policy goes into [docs/policy.md](docs/policy.md), and one to the tools or the protocol into [docs/agents.md](docs/agents.md). Terminal sessions in the documents are pasted from a real run.
- **The README's test count is still true.** The table under "How it is tested" gives exact numbers. After adding or removing a test, count again and correct the row:

  ```bash
  go test -count=1 -v ./... > /tmp/holdfast-tests.txt
  grep -c '^=== RUN' /tmp/holdfast-tests.txt              # all test cases
  grep '^=== RUN' /tmp/holdfast-tests.txt | grep -vc /    # test functions, with the 5 fuzz targets among them
  grep -c '^=== RUN   Fuzz.*/' /tmp/holdfast-tests.txt    # seed inputs of the fuzz targets
  ```

  The named sub-cases are what is left: all cases, less the functions and the seed inputs.
- **A line in [CHANGELOG.md](CHANGELOG.md)** for anything a user of the binary would notice, written as what changed for them. Work that is not released yet goes in the list at the top of the file, above the newest version: that version's heading has to stay the first `## ` heading, because the release reads the version from it and a test compares it with `server.json`.
- **One subject per pull request,** with a title that says what changed.

## Bugs and security

Report a bug as a GitHub issue with the command you ran, what it printed, what you expected, and the output of `holdfast version`. If a fact shows the wrong status, `holdfast why <id>` has its check and its history.

A vulnerability is reported privately, as [SECURITY.md](SECURITY.md) describes. Please do not open a public issue for one.

## Licence

Holdfast is under the [MIT licence](LICENSE). A contribution is accepted under the same licence.
