# The Trace — design

## How it is built

The trace walks the stream's lines in order. Under each line it reads
three maps of the standing: the declared outcomes, the requirements'
spans and the markers' spans; then the behaviors that cover each
requirement, the answers, the last execution and the orders.

```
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

## Implementation map

| Unit | Role |
|---|---|
| `internal/application/views.go` — `writeTrace` | the page |
| `internal/application/views.go` — `markerReasonOf` | the marker's reason on a line |
| `internal/application/views.go` — `orderOn`, and `demands.go`'s `orderLine` | the order riding a line |
| `internal/application/views.go` — `rowStatus`, `commandOf` | a row's standing and its command |
| `internal/domain/journal/journal.go` — `Standing.Answers`, `LineOutcomes`, `LastExecution` | the carriers the page reads |
