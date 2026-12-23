# Holdfast identity

**One idea:** a memory in which every fact carries a check that proves it.

## The product

- **Look:** a ledger. Blue-black like deep water (`#0a1014`), ruled with hairlines, with the state of the whole memory said in one sentence at the top. A light theme on cool paper (`#f4f7f9`) carries the same page for daylight.
- **Colour, 60/30/10:** blue-black dominant, near-white type (`#ebeff1`), and four state colours that are never used for anything but a state: green for what holds (`#56d1a3`), coral for what is broken (`#fb784f`), amber for what has gone stale (`#e1b75c`), violet for what the policy blocked (`#a7a5eb`). A fact with no check stays grey.
- **Type:** Archivo for everything you read, set tight in the headline. DM Mono for whatever came from the machine: evidence, checks, commands, ids and ages.
- **Voice:** plain and exact, the way a careful colleague reports. It says what is true and what to do about it: "3 facts are no longer true.", "Every check that ran holds.", "Not stored: the check fails right now, so this is not a fact yet.", "BROKEN: this was true once and is not now. Do not rely on it."
- **Signature details:**
  - The headline is a sentence that counts. Under it one bar shows the whole memory in proportion: broken, blocked, stale, unproven, holding.
  - A fact that stopped being true is struck through, with what its check found instead on the line below.
  - What needs a person comes first; what holds is at the bottom, each fact with its proof and its age.
  - Open a fact and it answers "how do you know?": the proof, the check with a Prove again button, the history, the record.
  - A blocked fact shows the one line a person would type to allow its check.
  - The demo has a rail of switches that change a pretend machine, so the ledger can be watched while facts stop being true.
  - The mark: a holdfast, the root a kelp grips the rock with.

## The README images

- **Straight, real, exact.** Every image is a capture of the live demo as a browser draws it, straight on and pixel for pixel. Nothing is drawn on top and nothing is staged around it: no perspective, no glow, no background plate, no shadow, no device frame, no added text. What the reader sees is what runs.
- **The edge.** Corners are rounded (10 CSS px on a desktop capture, 28 on a phone capture) and a one-pixel hairline in GitHub's own border colour is drawn on the edge (`#30363d` dark, `#d0d7de` light). Everything outside it is transparent, so an image sits on GitHub's page in either theme.
- **Dark and light.** Every image ships twice, the page in its own dark theme and in its own light theme, switched with `<picture>` and `prefers-color-scheme`.
- **Legible at the width GitHub shows it.** Desktop captures are taken at 2x from a window 1200 to 1280 CSS px wide and shown 840 wide; where a whole window would be too small to read, the capture is cropped to the part that makes the point. Phone captures are 390 x 844 at 3x and shown about 330 wide.
- **Format.** Lossless WebP. `docs/readme/` stays under 3 MB.
- **The set.** `hero` is the whole window, and the only one that moves: a loop of real frames in which the demo's own switch stops the API, starts it and stops it again, and the ledger reacts. `recall` is the ledger beside what a notes file and Holdfast each answer. `proof` and `blocked` are one fact each, opened on a phone.
- **Terminals are text.** A command-line session in the README is a fenced `console` block holding the output of a real run, never a picture.
- **The social card.** `social.png` (1280 x 640) is the page's ground colour, the name and the promise in Archivo, and one straight capture of the ledger. It is the repository's social preview and the demo's link card.
- **Source.** `make shots` builds the live demo and runs `docs/readme/src/shots.cjs`, which loads it in a headless Chromium, presses its switches and writes every image. The browser's clock starts at one fixed moment, so every build shows the same dates.
