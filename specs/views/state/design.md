# The State Page — design

## How it is built

The page is composed once per run into memory and written only when
its bytes differ from the file's. Its material is the standing, the
run's numbered universe and the run's one coverage fact.

```
# punchtape state — run <N>
<empty>
demands: <claimed>/<lines> lines; requirements <r> standing, <c> covered; markers: <m>
unresolved lines: <D1 (no outcome), D3 (work pending)>          — while any stands
queue: submission waiting | queue: empty
last no-new-demands: run <N>                                     — while the signature stands
corpus: v<version>, <n> behaviors
executions: last run <N> — <lines> exit <code>                   — while one stands
submissions: <a> accepted, <r> refused, <c> completed
machine at birth: <version>
verdict: #<n> on v<version>, run <run>, signature <12 hex><standing>   — while one stands
verdict history:                                                 — while events stand
- … and <n> more — see .punchtape/journal                        — when more than ten
- <event>
deferred orders:                                                 — while any stands
- <line> — <question> — <reason>
- <id>: <n> rows — <g> green (claims <f> files / <l> lines; digest <12 hex>)             — all green
- <id>: <n> rows (claims <f> files / <l> lines; digest <12 hex>) — <g> green, <s> stale   — some stale
- <id>: <n> rows (claims <f> files / <l> lines; digest <12 hex>) — <g> green, <s> stale, <r> RED
uncovered lines:                                                 — while holes stand
- <path>: <count> (<ranges>)                                     — the first ten files
… and <n> more files — see .punchtape/holes.md                   — when more than ten
excluded files:                                                  — while any stands
- <path> — <reason>
excluded lines: <n> ranges (<p> % of tree)
outside the universe: <n> files                                  — when a universe is declared
universe: <inside> of <all> files                                — when a universe is declared
<empty>
knowledge: <n> notes, <m> lessons — page <p> bytes (newest <a> notes, <b> lessons), ledger knowledge-all.md <l> bytes
trace: <n> lines — page <p> bytes (newest <k> lines), ledger trace-all.md <l> bytes
<empty>
next: <the instruction>
```

### What each count reads

- **claimed** — the stream's lines inside some requirement's span or
  some marker's span.
- **covered** — the requirements named in the covers of the corpus's
  behaviors.
- **a behavior's green, stale and red** — from the row facts: no fact
  is stale; a red fact is red; a fact of a claimless behavior is
  stale; otherwise green.
- **the shape of the claims** — the distinct files a behavior's
  claims name and the union of their lines.
- **the windowed pages** — the four sizes are the files' own, read
  from the disk as the run leaves it: the two windows land before the
  state page, so their bytes are this run's. A file that does not
  stand reads zero. The newest counts are the render's own.

The verdict's standing, the history and the hole spellings are
specified in `verdict/drift` and `coverage/claims`. A walk that fails
is named on the page in place of the tree's arithmetic; the page
still lands and the hole ledger is skipped.

Writing the page writes the hole ledger too, from the same coverage.

## Implementation map

| Unit | Role |
|---|---|
| `internal/application/views.go` — `writeState` | the page |
| `internal/application/views.go` — `fileSize` | a zone file's bytes as the disk carries them |
| `internal/application/windows.go` — `writeTrace`, `writeKnowledge` | the two windowed pages that land first and leave their counts |
| `internal/application/views.go` — `claimsShape` | the two numbers of a behavior's claims |
| `internal/application/views.go` — `behaviorRows` | green, stale and red from the facts |
| `internal/application/views.go` — `spellHoles` | a file's holes as one line |
| `internal/application/demands.go` — `briefAccounting`, `briefMap`, `unresolvedLines` | the demands' accounting |
| `internal/application/machine.go` — `judgments` | the excluded share and the marked words |
| `internal/application/machine.go` — `nextInstruction` | the last line |
