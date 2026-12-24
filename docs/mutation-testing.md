# Mutation testing

A mutation run changes the code in one small way at a time (a `<` into a `<=`, an `&&` into an `||`, a `+` into a `-`) and runs the tests against each change. A change that no test notices, a surviving mutant, is either a gap in the tests or a change that makes no difference, and this page lists every one that is left and says which it is.

## The run

| | |
| --- | --- |
| Tool | [Gremlins](https://github.com/go-gremlins/gremlins) v0.10.1. `make mutation` builds it into `.mutation/` at that version; it is not a dependency of the module. |
| Command | `make mutation` |
| Scope | Every package under `internal/`: `api`, `bundle`, `demo`, `engine`, `fact`, `mcp`, `policy`, `proof`, `serve`, `sim`, `store`, `web` and `world`. |
| Not in scope | `cmd/holdfast` and `cmd/holdfast-wasm` (the command line and the entry point of the demo), `tools/bundle`, and the page under `web/`, which is TypeScript. |
| What judges a mutant | The tests of the mutated package that execute the changed line. The tests of `cmd/holdfast`, the end-to-end scenarios in `e2e/` and the page's tests take no part, so a mutant they would catch still counts as a survivor here. |
| Excluded tests | None of the tests in scope needs root, a container or a network beyond the loopback address, so none is left out. Three of them skip when the suite is run as root. |
| Workers | 3, under `nice` |
| Limits | A mutant can turn a loop that ends into one that does not. Each run of the tests is stopped after two minutes at most, and when it holds more than 2 GB of memory; Go's collector is told to stay under 1 GiB (`GOMEMLIMIT`). |
| Time | About five minutes |
| The floor | The run fails when the score is under 95%. `make mutation MUTATION_FLOOR=90` sets another floor. |

**What keeps a mutant in bounds.** A mutant is code that nobody has read, running with your rights: a step that deletes a folder of its own can become one that deletes `/tmp`. [`scripts/mutation-sandbox.sh`](../scripts/mutation-sandbox.sh) runs Gremlins in a bubblewrap sandbox. The file system is read-only there, except for `.mutation/tree/`, a copy of the clone that stands in the clone's place. `/tmp`, `/var/tmp`, `/run` and every home folder are private and start empty. There is no network, no process but its own, and none of your environment variables but `PATH` and `TERM`. Without such a sandbox, on macOS included, `make mutation` refuses to start. On GitHub it runs directly, because the machine is thrown away afterwards. [`scripts/mutation-sandbox-test.sh`](../scripts/mutation-sandbox-test.sh) plants a step that deletes `/tmp`, the home folder, the folder above the clone and the clone, and checks that all four survive.

The report is written to `.mutation/mutation.json`, which the sandbox leaves in `.mutation/tree/`. One mutant can be run again alone with the id the report gives it:

```bash
make mutation MUTANT='internal/engine/engine.go:near:CONDITIONALS_BOUNDARY#2' MUTATION_SCOPE=./internal
```

## The result

| | Mutants | Killed | Survived | Cut off | Not covered | Score |
| --- | --- | --- | --- | --- | --- | --- |
| First run | 1,326 | 1,217 | 96 | 11 | 2 | 92.69% |
| Now | 1,326 | 1,273 | 42 | 10 | 1 | 96.81% |

The score is the one Gremlins calls test efficacy: killed, out of killed and survived. A mutant that was cut off, by the clock or by the memory limit, is not counted as killed, although its tests did not pass either. Of the 10, 9 ran out of time and 1 was stopped at the memory limit. The first run had no memory limit, and all 11 of its mutants that were cut off ran out of time.

Of the 96 survivors of the first run, 54 were real gaps, and so was one of the two lines no test reached. They are closed by 36 test cases in eight packages, in files named `mutation_test.go` (`mutation_unix_test.go` in `world`). No line of the program was changed. What the tests had not pinned down:

- **Recall under its limit.** When more facts match than the limit lets through, which ones are kept: the best matches, and among equal matches the ones that need attention.
- **Near matches.** Where "port" stops matching "portable" and "log" stops matching "logged", and that words of two letters such as "go" and "db" are matched on at all.
- **"Checked just now" on a list.** A list marked with a call's answers says so only for a fact whose check ran in that call.
- **A fact never proved on this machine,** as after a clone, with a network check: its check runs on the first recall.
- **The ends of ranges.** Status codes 100 and 599, port 65535, a digest made of nines, tags that use `z` and `0`, a check of exactly 1,000 characters, a pattern that compiles to exactly 1,000 steps, a file of exactly 1 GiB to fingerprint, four addresses in a line of evidence, a refusal of exactly 300 characters.
- **A name that resolves to no address** does not resolve. Read wrongly it would have held.
- **A command's ten seconds** against five for every other check.
- **A journal changed without changing its size:** replaced by a file that ends in the same line, or rewritten in place, also after a write that was cut short. Each is read again from the start.
- **A journal that cannot be written** is an error from `retract`, `vouch` and from recording proof, and changes nothing.
- **Replacing a fact** over and over never fills the store.
- **A fault inside a call the client cancelled** is still logged.
- **Smaller ones:** a path that goes through a file is not reported as a link out of the folder; half a pair of brackets around a host is not dropped; a policy line of 100 KiB is read; which issues of the registry's verdict count as objections; only a missing binary is blamed on the build; the age of a vouched note in the exported document.

### By package

| Package | Killed | Survived | Cut off | Not covered |
| --- | --- | --- | --- | --- |
| `api` | 23 | 0 | 0 | 0 |
| `bundle` | 56 | 0 | 0 | 0 |
| `demo` | 38 | 2 | 0 | 0 |
| `engine` | 211 | 13 | 1 | 0 |
| `fact` | 288 | 2 | 1 | 0 |
| `mcp` | 100 | 4 | 3 | 0 |
| `policy` | 138 | 2 | 4 | 0 |
| `proof` | 110 | 5 | 0 | 0 |
| `serve` | 21 | 0 | 0 | 0 |
| `sim` | 38 | 2 | 0 | 0 |
| `store` | 196 | 7 | 0 | 1 |
| `web` | 2 | 0 | 0 | 0 |
| `world` | 52 | 5 | 1 | 0 |

## The survivors that are left

All 42 were read one by one. None of them changes what the program does in a way a test could see without help from outside the program, and each is here with its reason.

### The changed comparison cannot come out differently (7)

The line is reached only when the two values differ, or the equal case was taken by the line before it, so `<` and `<=` decide the same.

- `engine/engine.go:216`, `:406`, `:409`, `:429`: an order is decided inside `if a != b`.
- `engine/text.go:142`, `:234`: `n > 1` follows a case for `n == 1`.
- `engine/engine.go:498` (`recent > 0`): with `recent` at zero the rest of the condition asks for proof that is younger than nothing and not from the future, which is never so.

### At the limit itself both sides do the same (13)

Cutting a text to its own length, copying none of a list, swapping an element with itself.

- `engine/engine.go:367`, `:413`; `sim/sim.go:210`, `:224`; `store/store.go:195`; `world/os.go:287`: a slice is cut to the length it already has.
- `world/os.go:274`: a body limit of zero reads nothing either way.
- `engine/engine.go:710`: the middle element of a reversed list is swapped with itself.
- `engine/engine.go:787`: two words of the same length are swapped before one is tested as the start of the other, which then means they are equal.
- `fact/fact.go:308`, `proof/proof.go:482`: a duration of exactly zero is treated as zero.
- `store/dir.go:225`: an empty mark is compared with nothing read, and matches.
- `store/dir.go:249`: with no new bytes in a journal, reading on reads none.

### A guard that only saves work (6)

Without it the same answer comes out by a longer way.

- `engine/engine.go:506`, `:549`: with no check due, an empty batch is recorded and the facts are read again unchanged.
- `mcp/server.go:138`: an empty line is handed on and dropped one step later.
- `world/os.go:155`: an error that is passed on at once is passed on at the end of the function instead.
- `proof/proof.go:333` (two mutants): the reader that feeds a pattern looks at its context every 1,024 characters. Counting down instead of up, or looking on all the other characters, still stops it when the context ends.

### Nothing reads the difference (11)

- `fact/check.go:359`: only an `unchanged` check writes its digest, so dropping the digest of any other kind changes nothing.
- `mcp/server.go:256` (two mutants): spaces, tabs and carriage returns at the end of a line are trimmed, and the JSON reader skips them anyway.
- `mcp/server.go:269`: a cancellation with no request id looks up the call in flight under an empty id, and there is none.
- `policy/policy.go:71` (`64*1024`): the first size of the buffer a policy file is read into. The largest size, on the same line, is tested.
- `policy/policy.go:284`: a reason that is exactly as long as its room goes through the cutting code and comes out whole.
- `demo/demo.go:237` (two mutants): the age of the demo's `README.md`. No fact in the demo asks how old that file is.
- `world/os.go:243`: 30 seconds for the headers of an HTTP answer. Every check ends after 5 seconds, so that limit is never the one that ends a request.
- `store/dir.go:309` (two mutants): whether an empty journal is looked at for a last line cut short. Looking reads before the start of the file, fails, and is ignored.

### It takes a failure the tests cannot stage (5)

- `store/dir.go:315`: the result of the write that appends to a journal. The mutant returns before the file is synced when the write worked, and goes on when it failed. A sync that was skipped shows only when the power goes, and a write that fails needs a disk that fills up between opening the file and writing to it. A journal that cannot be opened at all is tested.
- `store/dir.go:252`: a journal of exactly 256 MiB, the most that is read at once.
- `world/os.go:145`: the second look at a file after it is opened, which is there for a file swapped for a FIFO or a device between two system calls.
- `proof/proof.go:383`, `:429`: the text of an operating system's error is cut after its last `": "`. The mutant differs only for a message that begins with those two characters.

## Not covered (1)

`store/dir.go:183`: what happens when taking the file lock fails with an error other than an interrupted call. No test makes `flock` fail.

## Cut off (10)

Each of these makes a loop or a wait that never ends, so the tests neither pass nor fail: they hang until Gremlins stops them. That is a mutant the tests notice, and Gremlins still keeps it out of the score.

Out of time (9):

- `policy/policy.go:288`, `:289`, `:290`, `:293`: a loop over the characters of a text that no longer moves forward.
- `mcp/server.go:120`, `:141`, `:147`: the server's read loop no longer ends when its input does.
- `engine/engine.go:522`: results of finished checks are never handed over, so the call waits for its whole budget.
- `world/os.go:301`: a command's output is waited for without limit.

Over the memory limit (1):

- `fact/check.go:407`: a loop over the characters of a quoted argument that no longer moves forward, and writes a character on every turn. It reached 2 GB in seconds. In the program itself the loop moves forward on every turn and ends with the text.

One more ends differently from run to run. `proof/proof.go:333` makes the reader that feeds a pattern stop looking at its context. With three workers the test's own deadline fails it first and it is killed, which is how it is counted above; on a busier machine Gremlins' clock can get there first, and it is then listed as timed out.

## In CI

[`mutation.yml`](../.github/workflows/mutation.yml) runs `make mutation` once a week and whenever it is started by hand, with the same scope and the same floor as the local run, and keeps `.mutation/mutation.json` as an artifact. It is a workflow of its own, so the checks that run on every push are no slower for it.
