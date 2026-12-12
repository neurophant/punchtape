# The Report — design

## How it is built

The report is composed from three sources — the build's fact, the
executions' facts and the executed rows' reports — and from a list of
notes: the run's warnings and the verdict's notes. It is rewritten
whole whenever at least one of them exists beside a fact-changing
run; otherwise the previous report is left standing.

```
# punchtape report — run <N>
<empty>
build: <line>                      — when a build ran
<empty>
executions:                        — when executions ran
- <lines> — <command> — exit <code>
  stdout: <the output or its address>
no stale rows                      — when no row executed and no note stands
green: <n>                         — when at least one row held
<empty>
<reason>                           — one block a broken fact, first seen first
- <row key>
<empty>
<note>                             — the warnings, then the verdict's notes
```

### How the red rows group

Every executed row with no broken fact counts as green. Every broken
fact of the others becomes a block, in the order the facts were first
met across the rows, and under it the keys of the rows that broke on
it — a row with two broken facts is listed under both.

### The refusal's report

A refused run writes a different page under the same kind of header:
one line per refusal, then a blank line and the pointer to the slot.

### The gap

One helper places an empty line before a block only when the page does
not already end with one, so blocks are always separated by exactly
one empty line.

## Implementation map

| Unit | Role |
|---|---|
| `internal/application/views.go` — `writeReport` | the run's report |
| `internal/application/views.go` — `reportRefusals` | the refusal's report |
| `internal/application/views.go` — `gap` | one empty line, never two |
| `internal/application/views.go` — `commandOf` | a command as a human reads it |
| `internal/application/views.go` — `rowReport`, `initialViews` | a row's measured story; the newborn page |
| `internal/application/machine.go` — `run` | when the report is rewritten |
