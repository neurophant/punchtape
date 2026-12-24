# The Trace — design

## How it is built

The trace walks the stream's lines in order, one block a line. Under
each line it reads three maps of the standing: the declared outcomes,
the requirements' spans and the markers' spans; then the behaviors
that cover each requirement, the answers, the last execution and the
orders. The blocks serve both pages: the ledger `trace-all.md` and the
window `trace.md`.

```
# punchtape trace                       — the window
# punchtape trace — the whole stream    — the ledger
<empty>
… and <n> earlier lines — see .punchtape/trace-all.md   — the window, while lines stand outside it
D<n> «<the line's text>»
├─ no intent — unresolved (no outcome)
├─ intent: <outcome> — «<the retelling>»
│  └─ <requirement> (span <lines>)
│     └─ <behavior> (covers <requirement>)
│        claims: <the ranges, comma-joined>
│        row <i> PROOF: <command> → <green | stale | red>
│  └─ marker (reason: <the reason>)
│  └─ answer: <the text>
│  └─ execution (last): exit <code> — <12 hex of the output's digest>
│  └─ (execute pending)
│  └─ order (<state>): <the question>
│  └─ (ask pending)
│  └─ (work pending) | (describe pending)
```

One line of the stream shows exactly one of the branches under its
intent: a `work` or `describe` line its requirements — one branch a
requirement — or the pending mark; a `mark` line its marker's reason;
an `answer` line its text; an `execute` line the last execution when
that execution's lines include this one, else the pending mark; an
`ask` line the order riding it, else the pending mark.

A behavior appears under every requirement it covers. Its claims are
spelled as they stand. Only the rows that pin exact bytes are listed,
each with its standing.

### The ledger

Every block in the stream's order — the whole showcase.

### The window

The newest whole blocks that fit in 32000 bytes under the head and
the pointer line, oldest shown first; the newest block stands even
when it alone exceeds the limit — a page never opens empty. The
pointer's bytes are the page's too: a block is taken only when it and
the pointer naming the blocks it would hide both fit, and the pointer
only shrinks as more blocks join, so the page never grows past the
limit.

### Writing

Both pages are composed in memory and compared with the files' bytes;
only a difference is written. Neither head carries the run number: a
run that moved only its number leaves both files as they stand. The
ledger lands first, then the window that points to it.

## Implementation map

| Unit | Role |
|---|---|
| `internal/application/windows.go` — `writeTrace` | the two pages written |
| `internal/application/windows.go` — `tracePages` | the ledger's bytes, the window's bytes and the count of the lines the window shows |
| `internal/application/windows.go` — `traceBlocks`, `traceBlock` | the stream's blocks, one a line |
| `internal/application/views.go` — `markerReasonOf` | the marker's reason on a line |
| `internal/application/views.go` — `orderOn`, and `demands.go`'s `orderLine` | the order riding a line |
| `internal/application/views.go` — `rowStatus`, `commandOf` | a row's standing and its command |
| `internal/application/windows.go` — `windowed`, `tracePointer`, `pageWindow`, `traceHead`, `traceAllHead` | the window's arithmetic, its pointer, its limit and its heads |
| `internal/application/views.go` — `writeIfChanged` | a page written whole, only on a difference |
| `internal/application/machine.go` — `run` | where the two pages land, before the state page |
| `internal/domain/journal/journal.go` — `Standing.Answers`, `LineOutcomes`, `LastExecution` | the carriers the page reads |
| `internal/domain/zone/zone.go` — `TraceFile`, `TraceAllFile` | the two names |
