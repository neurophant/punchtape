# The Drift — design

## How it is built

### Seeing the drift

A verdict's record carries one scope a behavior: the behavior's id and
the claims digest it stood on when the verdict closed. At every run
that needs to know, the claims are measured again and compared scope
by scope. A living behavior whose current digest differs from its
recorded one has drifted. A behavior the verdict never certified
cannot drift: it has no scope.

### Naming the witness

The journal's run records are the witnesses. The machine walks the
runs past the verdict's own run and asks, for every executed row of a
drifted behavior, whether the row's recorded proof recomposes over the
verdict's recorded claims digest. When it does, the row ran while the
claims still equaled the certified ones and that run saw nothing. The
first run whose row's proof does not recompose is the witness — the
row was measured against a moved tree. When no run qualifies, the
drift is younger than every execution and the current run is named.

### Naming the drift

A drift is named by a submission: the machine asks whether the last
accepted submission's record stands after the witness run's record in
the journal. Until then the drift is the third blocker.

### The history

The history is one pass over the journal's records, in order:

- a verdict record enters `run <run>: verdict #<n> on v<version>
  recorded — <signature>`, and marks that a verdict was seen;
- a run record with red rows, once a verdict was seen, enters
  `run <n>: <count> rows RED — drift: <keys>` and opens a drift;
- a run record with no red row while a drift is open enters
  `run <n>: healed` and closes it.

The render never invents: what the journal does not carry, the history
does not say. The state page shows the last ten events and counts the
rest. When a verdict is recorded over an open drift, the report names
both runs: the one that caught it and the one that went green again.

### The verdict's line on the state page

The line names the verdict and then exactly one standing, in this
precedence: open in drift; standing over uncovered lines; standing.

## Implementation map

| Unit | Role |
|---|---|
| `internal/application/views.go` — `driftSince` | whether a drift stands and which run is its witness |
| `internal/application/machine.go` — `driftNamedBySubmission` | whether a submission landed after the witness |
| `internal/application/views.go` — `historyEvents`, `historyEvent` | the chronicle from the records |
| `internal/application/machine.go` — `verdictBlockers` | the drift as the third gate |
| `internal/application/machine.go` — `run` | the closing report's note of a heal |
| `internal/application/views.go` — `writeState` | the verdict line and the history block |
| `internal/domain/journal/journal.go` — `Verdict`, `VerdictScope` | the scopes a drift is measured against |
