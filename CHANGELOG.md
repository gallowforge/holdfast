# Changelog

## 0.2.1

"Checked just now" means only that the check ran in the call, a client that does not wait for the handshake keeps its name, and the documents show what the tool prints. Facts, checks, the store and the agent's four tools are unchanged.

- **"checked just now" is written only for a check that ran in the call.** `recall` uses a network or command answer again when it is less than 30 seconds old. When that answer was under five seconds old its line still read "checked just now", the same words a check that had just run gets, so an agent that had stopped a service a moment earlier could take an old answer for fresh proof. An answer that is used again now always gives its age, from `checked under 1s ago` upward. `holdfast list` and `holdfast why` run no check, and give the age of the last proof in the same way.
- **A check that ran in the call says so, however long the call took.** In a call that waited on a slow check, the checks that had finished early were shown as `checked 5s ago`, as if their answers were old ones. They read `checked just now`. So do the facts `holdfast brief` has just proved.
- **The `recall` tool tells the agent how to read the line.** Its description said HOLDS means the check passed just now. It now says that the line gives the time, and that an answer from the network or from a command may be up to 30 seconds old, and names `verify` as the tool that runs every check.
- **A client that sends its first calls without waiting for the handshake keeps its name.** Requests are handled as they arrive, so a call written right behind `initialize` could be stored before the client's name was known, with no author. `initialize` is now answered before the next message is read: its answer comes first, and what follows is stored under the name the client gave.
- **The documents show full paths where the tool prints them.** Four sessions in `docs/` showed `~/app` where `holdfast init`, `holdfast policy`, `holdfast trust` and the server print the whole path. They are recorded again, and every session that shows a list is recorded with its real ages.
- **The README's first picture is taken again.** In the demo, the page proves every fact and then asks the question, so the answer on the right uses the page's own proof again. It now reads `checked under 1s ago` where it read `checked just now`. The other pictures came out byte for byte the same.
- **A test comment says only what the test shows.** It named three agent clients as speaking the older protocol revisions. The test's client is the test itself; no released client is run.

## 0.2.0

A binary knows its version however it was built, the first hints fit any agent client, and the README shows the real screens. Facts, checks, the store and the agent's four tools are unchanged.

- **A `go install` build knows its version.** A binary built with `go install github.com/gallowforge/holdfast/cmd/holdfast@latest` called itself `dev`. It now reports the module version the Go command recorded in it, on the command line and to the agent's client.
- **A build without the ledger says where to get one.** `holdfast serve` from a binary that carries no page answers only the API. Its note now says that `go install` builds are made that way, and that the release binaries and `make build` carry the page.
- **The first hints fit any agent.** `holdfast init` and the empty ledger name `holdfast mcp` as the command an agent's client runs, with Claude Code's line as one example. They used to show only that line.
- **Selected text and a note's flash keep the hue of the page.** The highlight behind selected text, and the brief wash on a note whose status has just changed, carried the red cast that the hovered row had before 0.1.1.
- **Release binaries are built with the current Go.** The release and the checks before it used the oldest Go that `go.mod` allows. They now use the current stable release, and the oldest one runs the tests in a job of its own.
- **`make verify` runs everything CI runs.** Each step of the workflow is one target of the Makefile, so a step can be run alone.
- **Nothing the page is built with has a known vulnerability.** `npm audit` reported six advisories in an HTML parser that a build plugin depends on. It is now taken at a release that has the fixes. None of it reaches the binary.
- **The README's pictures are straight captures of the live demo**, in its dark and its light theme, and its terminal sessions are text. `make shots` takes the pictures again.

## 0.1.1

Three repairs to the ledger's page. Nothing changes on the command line or for an agent.

- **The headline keeps its word gaps.** The narrow type it is set in closed the gap after an r, so "no longer true" read as "no longertrue".
- **A hovered row is the page's own grey.** Pointing at a fact turned its row maroon in the dark theme and pink in the light one. The same fault put a faint red cast on every claim, most of all on a note that is fading, and on the placeholders of the form for a new fact. All three now keep the hue of the page.
- **The browser's own bar matches the page.** The colour the page hands the browser for its toolbar was a shade off the page's ground in both themes.

## 0.1.0

The first release.

- **Facts that carry their proof.** A fact is a claim and a check. The check runs when the fact is stored, and a claim whose check fails is refused. It runs again before the fact is recalled.
- **Ten kinds of check.** `file`, `contains`, `matches`, `unchanged`, `fresh`, `http`, `port`, `dns`, `cmd` and `says`, each of which can be turned around with `not`.
- **Five statuses.** HOLDS, BROKEN, BLOCKED, UNPROVEN and STALE. A check that did not finish is shown as TIMED OUT, never as HOLDS; as JSON its status is `timed_out`, and an export lists it under a heading of its own.
- **Notes.** A fact with no check is a note. It names who wrote it, goes stale after 30 days, and only a person can vouch for it.
- **A policy only a person widens.** Checks read the project folder and reach this machine by default. Every other folder, host and command needs a line a person wrote, and a policy that arrives with a clone does nothing beyond the defaults until it is approved on that machine. A blocked fact names the one command that would allow its check, in a field of its own (`fix`). That command is given whole or not at all: where the line would be too long, as with a file deep inside long folder names, it is the path in the reason that is shortened.
- **Four tools for the agent.** `remember`, `recall`, `verify` and `retract`, over the Model Context Protocol on stdio, with and without the `initialize` handshake.
- **A command line.** `add`, `list`, `check`, `recall`, `why`, `vouch`, `retract`, `brief`, `export`, `policy`, `allow`, `trust` and `compact`. `holdfast check` exits 1 when a fact is broken or could not be checked in time.
- **The ledger.** `holdfast serve` opens every fact, its proof and its history in a browser, on this machine only.
- **Shared facts, local proof.** `facts.jsonl` is committed and merges as a union; `evidence.jsonl` stays on the machine that gathered it.
- **A live demo.** The same engine compiled to WebAssembly, on a pretend machine you can change.
- **Binaries** for Linux and macOS, amd64 and arm64. No dependencies.
