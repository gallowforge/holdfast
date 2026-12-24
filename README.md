# Holdfast

A memory for coding agents in which every fact carries a check that proves it.

[![ci](https://github.com/gallowforge/holdfast/actions/workflows/ci.yml/badge.svg)](https://github.com/gallowforge/holdfast/actions/workflows/ci.yml)
[![release](https://img.shields.io/github/v/release/gallowforge/holdfast)](https://github.com/gallowforge/holdfast/releases/latest)
[![licence](https://img.shields.io/github/license/gallowforge/holdfast)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/gallowforge/holdfast.svg)](https://pkg.go.dev/github.com/gallowforge/holdfast)

<p align="center">
<a href="https://gallowforge.dev/holdfast/">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/readme/hero-dark.webp">
    <img src="docs/readme/hero-light.webp" alt="The Holdfast ledger in the live demo, for a pretend project called atlas. The API has been stopped on the pretend machine, the headline reads 2 facts are no longer true, and the two facts are struck through with what each check found: localhost:8080 does not accept connections, and the health endpoint did not answer. On the right, a notes file still says the API listens on port 8080, and Holdfast answers the same question with BROKEN. The picture is a loop: the API is started again and every check holds, then it is stopped and the two facts break again." width="840">
  </picture>
</a>
</p>

<p align="center"><a href="https://gallowforge.dev/holdfast/"><b>Live demo</b></a> &nbsp;·&nbsp; <a href="#quickstart"><b>Quickstart</b></a> &nbsp;·&nbsp; <a href="#how-it-works">How it works</a> &nbsp;·&nbsp; <a href="docs/checks.md">Checks</a> &nbsp;·&nbsp; <a href="docs/policy.md">Policy</a> &nbsp;·&nbsp; <a href="docs/agents.md">Agents</a> &nbsp;·&nbsp; <a href="#how-it-is-tested">Tests</a></p>

A coding agent keeps notes between sessions: the port the API listens on, the Go version, how a release is cut. Each note is right on the day it is written. Then someone upgrades Go, renames the release target or moves the database, nothing tells the notes, and the next session acts on something that stopped being true weeks ago.

**In Holdfast every fact is stored with a check, and the check runs again before the agent is given the fact.** What still holds comes back with its evidence. What has stopped being true comes back marked BROKEN, with what the check found instead. It is one static binary with no dependencies: a command line for you, an MCP server for the agent, and a ledger to read in a browser.

## It notices when a fact stops being true

A notes file goes on saying "Go is pinned to 1.24" for as long as nobody edits it. In Holdfast the same sentence is stored with the check `contains go.mod "go 1.24"`, and when the agent asks about the Go version, that check runs first. A check that reads a file runs on every recall; an answer from the network or from a command is reused for up to 30 seconds. So HOLDS means proved moments ago, and BROKEN arrives with what was found instead, when the fact last held, and a plain instruction not to rely on it.

The [live demo](https://gallowforge.dev/holdfast/) puts the two side by side: change the pretend machine, ask the question, and compare what a notes file answers with what Holdfast answers. Here Go has been upgraded to 1.25 and nobody was told:

<p align="center">
<a href="https://gallowforge.dev/holdfast/">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/readme/recall-dark.webp">
    <img src="docs/readme/recall-light.webp" alt="The ledger and the recall pane of the live demo after Go was upgraded to 1.25. The headline reads 1 fact is no longer true, and the fact Go is pinned to 1.24 is struck through with proof failed: go.mod does not contain go 1.24. On the right, the question Which Go version does the project use? has two answers. The notes file still says Go is pinned to 1.24, marked No longer true, nothing in the file says so. Holdfast answers BROKEN, with the failed proof, the check, and the advice not to rely on it." width="840">
  </picture>
</a>
</p>

## A wrong fact cannot be stored

A fact has to be true at the moment it is stored. `holdfast add` and the agent's `remember` tool run the check first, and if it fails the fact is refused with the reason, so an agent cannot write a guess into memory as if it were proved. Here `go.mod` says `go 1.24`:

```console
$ holdfast add "Go is pinned to 1.25" --check 'contains go.mod "go 1.25"'
Not stored: the check fails right now, so this is not a fact yet: go.mod does not contain "go 1.25". Correct the claim or the check; or, to record that something is not so, start the check with "not".
$ holdfast add "Go is pinned to 1.24" --check 'contains go.mod "go 1.24"'
Stored, and proved just now.
HOLDS     f-4p56k9  Go is pinned to 1.24
          proof: go.mod contains "go 1.24" (line 3) · checked just now
```

To record that something is not so, start the check with `not`. A fact that cannot be tested is kept as a note instead: it is marked UNPROVEN, it carries its author, and after 30 days it turns STALE unless a person vouches for it again. A note never reads as proof.

## Every fact carries its proof, and checks stay inside what you allowed

Open a fact in the ledger and it answers the question you would ask a colleague: how do you know? It shows the evidence from the last check (the line in the file, the status that came back, the address that answered), the check itself, every time it held or broke, and who stored it. `holdfast why <id>` prints the same in a terminal, and `holdfast export` writes the whole memory as Markdown. Evidence says where the proof was found, never the content of a file or the body of a response.

A memory that runs checks must not become a way to read your disk or probe your network. A policy file says what checks may touch, and it starts narrow: files inside the project folder, and network addresses on this machine. Only a person widens it, with `holdfast allow` or by editing the file; none of the agent's four tools can. A check outside the policy is not run, and its fact shows as BLOCKED together with the line a person would type to allow it. Commands are off until you allow them one by one, and they run without a shell. A policy that grants more than the defaults and arrives inside a cloned repository does nothing until you approve it on your own machine with `holdfast trust`. The rules are in [docs/policy.md](docs/policy.md), and what they do and do not protect is in [SECURITY.md](SECURITY.md).

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/readme/proof-dark.webp">
    <img src="docs/readme/proof-light.webp" alt="A fact that holds, opened on a phone: The health endpoint answers 200 with ok. Under PROOF: http://localhost:8080/healthz answered 200 and the body contains ok, checked just now, took 133 ms. Then the check with a Prove again button, a history of holds, broken, holds, and a record of who remembered it." width="330">
  </picture>
  &nbsp;&nbsp;
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/readme/blocked-dark.webp">
    <img src="docs/readme/blocked-light.webp" alt="A blocked fact, opened on a phone: The billing service answers from this machine. Under NOT CHECKED: the policy does not allow connections to billing.example.net. Only a person can allow the check, by running holdfast allow net billing.example.net. Then the check, its history and its record." width="330">
  </picture>
</p>

## Shared facts, local proof

The facts live in `.holdfast/facts.jsonl`, a plain file meant to be committed, so a team and every agent it uses share what is known about the project; two branches that each add facts merge without conflicts. The proof lives beside it in `evidence.jsonl`, which stays out of git, because proof is about one machine at one moment. On a fresh clone every fact arrives unchecked and is proved again there. In this project two facts hold on the machine that stored them. `holdfast list` runs no check, so each line gives the age of its last proof:

```console
$ holdfast list
2 facts: 2 hold.

HOLDS     f-ye3tbs  Go is pinned to 1.24
          proof: go.mod contains "go 1.24" (line 3) · checked 5s ago
HOLDS     f-rr33j9  The app reads its database address from .env
          proof: .env contains "DATABASE_URL=" (line 2) · checked 8s ago
```

`.env` is ignored by git, so a clone of the repository has the facts and not the file. The same two facts, proved again in the clone:

```console
$ holdfast check
Proved again just now. 2 facts: 1 broken, 1 holds.

BROKEN    f-rr33j9  The app reads its database address from .env
          proof failed: .env does not exist · checked just now
          check: contains .env DATABASE_URL=
HOLDS     f-ye3tbs  Go is pinned to 1.24
          proof: go.mod contains "go 1.24" (line 3) · checked just now

BROKEN: this was true once and is not now. Do not rely on it. If you find out what is true now, remember that with replaces set to the old id.
$ echo $?
1
```

`holdfast check` exits 1 when a fact is broken or could not be checked in time, so it also works in CI or a pre-commit hook: the build fails when the repository stops matching what the team wrote down about it.

## Why it is different

| | A notes file | A memory that stores text | Holdfast |
| --- | --- | --- | --- |
| What is stored | A sentence | A sentence and its embedding | A claim, the check that proves it, and the evidence from each run |
| When the project changes | Nothing happens | Nothing happens, or a scan someone has to run | The next recall runs the check and says BROKEN |
| Storing something false | Accepted | Accepted | Refused, when the fact has a check |
| What the agent is told | The sentence | The nearest sentences | The status, the evidence, how old the proof is, and what to do about it |
| What it needs | Nothing | Usually a database, a model or a service | One binary, and two files in your repository |

Holdfast is not the only memory that cares about staleness: some scan for drift, and some let an agent mark an entry as verified. The difference here is narrower and stricter. Each fact declares its own test, and that test is the gate both for storing the fact and for getting it back.

## Quickstart

The quickest look is the [live demo](https://gallowforge.dev/holdfast/): the real ledger in a browser tab, on a pretend project whose machine you can change. Nothing is installed and nothing is sent anywhere.

To run it yourself, take the binary for your system from the [releases page](https://github.com/gallowforge/holdfast/releases/latest). There are four: Linux and macOS, each for amd64 and arm64. These lines pick the right one, check it against the published checksums and put it on your path:

```bash
os=$(uname -s | tr '[:upper:]' '[:lower:]')                    # linux or darwin
arch=$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/')     # amd64 or arm64
base=https://github.com/gallowforge/holdfast/releases/latest/download
curl -fsSLO "$base/holdfast-$os-$arch" && curl -fsSLO "$base/SHA256SUMS"
grep "holdfast-$os-$arch" SHA256SUMS | sha256sum -c -           # on macOS: shasum -a 256 -c -
sudo install -m 755 "holdfast-$os-$arch" /usr/local/bin/holdfast    # or any folder on your PATH
holdfast serve --demo        # the same demo, served from your machine
```

The binary is static and needs nothing else on the machine. With [Homebrew](https://brew.sh), on macOS or Linux, `brew install gallowforge/tap/holdfast` installs the same release binary, and `brew upgrade` follows new releases. With Go 1.24 or newer, `go install github.com/gallowforge/holdfast/cmd/holdfast@latest` works too. It builds the command line and the MCP server but not the browser ledger, because the page is built with Node and is not kept in the repository; `holdfast serve` from such a build answers only the API, and says so. The release binaries carry the page.

### The whole idea in a minute

Make a project that pins Go to 1.24:

```bash
mkdir atlas && cd atlas
printf 'module example.com/atlas\n\ngo 1.24\n' > go.mod
holdfast init
```

Store that as a fact, together with the check that proves it:

```console
$ holdfast add "Go is pinned to 1.24" --check 'contains go.mod "go 1.24"'
Stored, and proved just now.
HOLDS     f-4p56k9  Go is pinned to 1.24
          proof: go.mod contains "go 1.24" (line 3) · checked just now
```

Now somebody upgrades Go and tells nobody. The next time anyone asks, the check runs first:

```console
$ printf 'module example.com/atlas\n\ngo 1.25\n' > go.mod
$ holdfast recall "which go version do we use"
1 fact: 1 broken.

BROKEN    f-4p56k9  Go is pinned to 1.24
          proof failed: go.mod does not contain "go 1.24" · checked just now · it last held just now
          check: contains go.mod "go 1.24"

BROKEN: this was true once and is not now. Do not rely on it. If you find out what is true now, remember that with replaces set to the old id.
```

Store what is true now, in place of the old fact (your id will differ; use the one `recall` printed):

```console
$ holdfast add "Go is pinned to 1.25" --check 'contains go.mod "go 1.25"' --replaces f-4p56k9
Stored, and proved just now.
HOLDS     f-vjd644  Go is pinned to 1.25
          proof: go.mod contains "go 1.25" (line 3) · checked just now
$ holdfast list
1 fact: 1 holds.

HOLDS     f-vjd644  Go is pinned to 1.25
          proof: go.mod contains "go 1.25" (line 3) · checked 4s ago
```

### Give it to your agent

```bash
cd your-project
holdfast init        # creates .holdfast; commit it
```

Then tell the agent's MCP client to run `holdfast mcp`. It is a local process on standard input and output: no port, no account, no key.

| Client | Setup |
| --- | --- |
| Claude Code | `claude mcp add holdfast -- holdfast mcp` |
| Codex CLI | `codex mcp add holdfast -- holdfast mcp` |
| Cursor, and most other clients | an `mcpServers` entry with the command `holdfast` and the argument `mcp` |

### Install as an MCP server

Holdfast is in the [official MCP Registry](https://registry.modelcontextprotocol.io/) as `io.github.gallowforge/holdfast`. A client or a catalogue that reads the registry finds it under that name, with the current version, the file to install and that file's SHA-256; [this address](https://registry.modelcontextprotocol.io/v0.1/servers/io.github.gallowforge%2Fholdfast/versions/latest) returns the entry.

The file is `holdfast.mcpb`, an MCP bundle that every release carries: one file for Linux and macOS on amd64 and arm64, with nothing to put on your `PATH`. A client that installs bundles asks once for the project folder and starts the server on it. In Claude Desktop that is Settings, Desktop app, Manage beside Extensions, Advanced settings, Install Extension, and then the file. The clients in the table above are set up with a command instead, and use the binary.

[docs/agents.md](docs/agents.md) has each of these in full, and what to do when a client starts the server in another folder. The agent gets four tools, `remember`, `recall`, `verify` and `retract`, and a short instruction on when to use each: recall before relying on something it believes about the project, remember with a check whenever the fact can be tested. For an agent without MCP, `holdfast brief` prints a proved summary to hand over when a session starts. `holdfast serve` opens the ledger for your own project.

### Build from source

Needs Go 1.24 or newer, Node 22 or newer for the page, and `make`.

```bash
git clone https://github.com/gallowforge/holdfast.git && cd holdfast
make            # builds the page, then bin/holdfast with the page inside
make verify     # everything CI runs: tests, formatting, every release target, the MCP bundle, the end-to-end scenarios, the demo
make pages      # the live demo as a static site, with the engine as WebAssembly
make shots      # this README's pictures, captured from the live demo (needs a Chromium for Playwright, and ImageMagick)
```

## How it works

One binary with three faces over the same small engine. `holdfast mcp` serves the agent over stdio. `holdfast serve` serves the ledger to a browser on this machine. The command line is for you and for scripts. All three read and write the same two files in `.holdfast`, and every check they run goes through the same policy.

| Question | Method |
| --- | --- |
| What is a check? | One line in a small grammar of ten kinds: `file`, `contains`, `matches`, `unchanged`, `fresh`, `http`, `port`, `dns`, `cmd` and `says`, each of which can be turned around with `not`. It is parsed into a structure when the fact is stored and never passed to a shell. [docs/checks.md](docs/checks.md) has every kind with real output. |
| When is a fact proved again? | On every recall: file checks always, network and command checks unless the last answer is less than 30 seconds old. `holdfast check` and the `verify` tool prove everything. Eight checks run at once, a recall gives all of them 12 seconds in total, and a check that did not finish is shown as TIMED OUT, never as HOLDS. |
| How does recall find facts? | The words of the question are matched against each claim, its tags and its check. Problems come first: broken, then blocked, stale, unproven, and what holds. There is no model and no embedding, so the same question always gets the same answer. |
| Where do facts live? | `facts.jsonl` is an append-only journal: adding, retracting, replacing and vouching are each one line, and git merges two branches of it as a union. `evidence.jsonl` holds what each check found on this machine and is ignored by git. `holdfast compact` shrinks it. |
| How are checks confined? | A file is opened inside an allowed folder with Go's `os.Root`, which refuses any path or symbolic link that leads out of it. A network check is judged at the moment of connecting, on the address actually being dialled, so a public name that points at a private address is treated as private. Redirects are judged again, requests are GET only, and a command must match a line a person wrote. |
| How does a cloned policy stay inert? | Approval is the SHA-256 of the policy text together with the folder it is in, kept in your own configuration folder, outside every repository. A repository cannot bring its approval along. A file that allows more than the defaults does nothing until you approve it, and any later change to it needs approving again; a file that allows only the defaults needs no approval. |
| How does the agent connect? | The Model Context Protocol over stdio, in both of its forms: with the `initialize` handshake (revisions 2024-11-05 to 2025-11-25) and without one (2026-07-28). Each answer is text for the model and the same content as structured data. |
| How is the ledger kept private? | It listens on loopback and refuses any other address without `--expose`. Every request must carry a header that a page on another site cannot send, the Origin and Host are checked, and a strict Content-Security-Policy forbids inline script. |
| How does the live demo run without a server? | The engine is compiled to WebAssembly and given a pretend machine (files, ports, hosts, a clock) inside the tab. The page is the one the binary serves; nothing is sent anywhere. |

The longer account is in [docs/how-it-works.md](docs/how-it-works.md).

## How it is tested

`make verify` runs everything below except the two rows marked CI only, in the order [`ci.yml`](.github/workflows/ci.yml) runs it on every push.

| Suite | Count | Command |
| --- | --- | --- |
| Go tests, with the race detector | 1,697 test cases, all passing, none skipped: 540 test functions with 613 named sub-cases, and 5 fuzz targets whose 539 seed inputs run as cases | `make race` |
| Fuzz targets | 5: the check grammar and its word splitting, the MCP transport and its line reader, and the web API's dispatcher | `go test -fuzz=FuzzParseCheck ./internal/fact` |
| The page | 37 tests in 4 files, and a typecheck: its reading of statuses, ages and evidence, and the check grammar it shows, guarded against drifting from the engine's | `make page-test` |
| End to end | 6 scenarios against the binary that ships: a person at the command line, an agent over the pipe with and without a handshake, a client that installs the MCP bundle, facts travelling through `git clone` while the proof stays home, and the ledger answering only its own page | `make e2e` |
| What a release publishes | the four binaries and the MCP bundle built from them, with their checksums; then that bundle is unpacked and started the way an MCP client does it | `make release bundle-test` |
| The entry for the MCP Registry | the registry is asked whether it would accept `server.json`, against its published schema and its own rules; nothing is published | `make registry` |
| Every release target compiles | linux and darwin, amd64 and arm64 | `make cross` |
| No demo code in the binary | the page inside the binary is searched for the demo's loader | `make sealed` |
| The live demo builds | the page and the engine as WebAssembly | `make pages` |
| Formatting and static checks | `gofmt`, `go vet` | `make fmt vet` |
| Secrets | gitleaks over the full history | `make leaks` |
| The Go tests on macOS | file locking and path resolution differ there | CI only |
| The Go tests on Go 1.24 | the oldest Go that `go.mod` allows | CI only |

The Go count is the number of `=== RUN` lines printed by `go test ./... -v`; the 6 end-to-end scenarios are among them, and run a second time against the built binary. What the tests cover: the check grammar and every kind of check, path and network confinement, the policy and its approval, the journal and its locking between processes, recall and its ranking, the time budgets, both forms of the MCP protocol, the web API and its protections, the demo's pretend machine, the command line, and the MCP bundle with the script that picks its binary. Each issue found in review before the first release is held by a regression test, in the `review_test.go` and `audit_test.go` files.

## Limits

- **Linux and macOS only.** The store locks its files in a way that is specific to Unix, so there is no Windows binary. The tests run in CI on Linux amd64 and on macOS arm64. The linux/arm64 and darwin/amd64 binaries are cross-compiled and are not run by CI.
- **A check proves what it tests and nothing more.** `port localhost:8080` proves that something accepts connections there, not that it is your API. Write the check that would fail if the claim were false.
- **Recall matches words.** There is no model and no embedding, so `database` does not find a fact that says only `Postgres`. Tags make a fact findable under the words people use.
- **Some facts cannot be tested.** They are kept as notes, marked UNPROVEN, and go stale. Holdfast does not pretend to prove them.
- **MCP over stdio only.** There is no HTTP transport. The server is tested by the suite's own client over a real pipe, and so is the MCP bundle, which that client unpacks and starts on Linux; the client setups in [docs/agents.md](docs/agents.md) follow each vendor's documentation, and no third-party client runs in CI.
- **One project, one machine at a time.** Facts travel through git. There is no server, no sync and no account, and proof is never shared between machines.
- **The ledger has no login.** It listens on loopback only. `--expose` puts it on the network for anyone who can reach it.
- **An agent that has a shell can do what a shell can**, including editing the policy. The policy keeps the memory from being a way around your agent's own permissions; it is not a sandbox. [SECURITY.md](SECURITY.md) spells out both sides.

## FAQ

<details>
<summary><b>Why is it called Holdfast?</b></summary>
<br />
A holdfast is the part of a seaweed that grips the rock. It does not feed the plant; it only keeps it from drifting. That is the whole job here: keeping what an agent believes fastened to what is true. The mark is one.
</details>

<details>
<summary><b>Does it replace CLAUDE.md or AGENTS.md?</b></summary>
<br />
No. Instructions and conventions belong there: how you like commits written, which folder holds what. Holdfast is for facts about the project and the machine that can stop being true without anyone noticing: ports, versions, paths, hosts, how something is built or released.
</details>

<details>
<summary><b>What about a fact that cannot be tested?</b></summary>
<br />
It is stored as a note. A note is marked UNPROVEN, names who wrote it, and turns STALE after 30 days (or the time you give with <code>--ttl</code>) unless a person confirms it with <code>holdfast vouch</code>. The agent is told plainly that nothing proves it. Only a person can vouch; an agent cannot.
</details>

<details>
<summary><b>Can an agent use a check to run anything it likes?</b></summary>
<br />
No. <code>cmd</code> and <code>says</code> run only commands a person has allowed, line by line, without a shell, with a ten-second limit. The honest edge: an agent that already has a shell can do whatever a shell can, including editing the policy. The policy is there so that the memory itself is never the way around your agent's own permissions, and so that a repository you clone cannot bring its own. <a href="SECURITY.md">SECURITY.md</a> spells out both sides.
</details>

<details>
<summary><b>Does it call a model or send anything anywhere?</b></summary>
<br />
No model, no embeddings, no telemetry, no account. The only network traffic is the checks you stored, and by default those may reach nothing beyond your own machine.
</details>

<details>
<summary><b>Which agents does it work with?</b></summary>
<br />
Any client that speaks the Model Context Protocol over stdio. <a href="docs/agents.md">docs/agents.md</a> has the exact setup for Claude Code, Cursor and Codex CLI, the three settings any other client needs, and a paragraph to put in CLAUDE.md or AGENTS.md so the agent reaches for it.
</details>

<details>
<summary><b>How does the live demo run without a server?</b></summary>
<br />
The same engine is compiled to WebAssembly (<code>make pages</code>) and runs in your tab against a pretend machine. The switches change that machine the way a colleague would change a real one, without telling anybody, and the facts find out for themselves.
</details>

## Contributing

Issues and pull requests are welcome, especially a new kind of check, or the setup for an agent that [docs/agents.md](docs/agents.md) does not cover yet. Run `make verify` first, and keep demo data obviously fake. [CONTRIBUTING.md](CONTRIBUTING.md) has the first change step by step, where things are, and how the tests are organised. The pictures in this README are straight captures of the live demo, taken by [`docs/readme/src/shots.cjs`](docs/readme/src/shots.cjs); `make shots` takes them again.

## Security, changelog, licence

How checks are confined, and where the protection ends, is in [SECURITY.md](SECURITY.md); report a vulnerability privately to the address there. Changes are listed in [CHANGELOG.md](CHANGELOG.md). The licence is [MIT](LICENSE).

Made by Ali Husain: [gallowforge.dev](https://gallowforge.dev).
