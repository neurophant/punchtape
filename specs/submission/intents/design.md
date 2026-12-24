# The Intents — design

## How it is built

### The six outcomes and their carriers

| Outcome | Carrier | Where the carrier lives |
|---|---|---|
| `answer` | the answering text | the intent's own `text` |
| `execute` | the command | the intent's own `run` |
| `work`, `describe` | a requirement | the registry, its lines carrying the line |
| `mark` | a not-a-requirement marker | the registry, on the line |
| `ask` | an open order in the state `awaiting` | the registry, riding the line |

The first two ride inside the intent and need nothing beside it; the
other four need a registry part, which must stand in the same
document — an outcome whose carrier is missing is a refusal at the
intent's own place.

### The gate

One function judges the intents, in this order for each intent:

1. the lines list is not empty and every spelling resolves in the
   stream;
2. the outcome is one of the six;
3. the retelling is not blank;
4. the carrier's shape — a text only on an answer, a command only on
   an execution;
5. no line of the intent already carries an outcome — journaled
   earlier or declared by an earlier intent of this same submission;
6. the carrier stands on every line of the intent.

Then, across the whole submission: every line of the stream's
unjournaled tail is declared by some intent. The map the sixth check
reads is the post-merge span map — the submission's own requirements
and the standing ones.

### What the fold keeps

Accepting a submission applies its intents to the standing, line by
line: the outcome, the retelling and the corpus version for every
declared line; the answering text for an `answer`; the command for an
`execute`. The same application runs in the fold, so a replayed
journal and a live run keep one truth.

Three outcomes never pend afterwards because their carriers are
records that only ever replace in place: an answer's text, an
execution's command, and a line's property of having been asked.

### The tree lock

Whether a submission locks the tree is decided from the parsed
document alone: it declares at least one intent, none of them is
`work`, and no build stands in the corpus or in the document. A
locked run measures the tree's digest over the counted universe before
the submission lands and after the rows ran. A difference is one
`tree-lock` record — the two digests — and a standing hold on the
machine.

The hold is read by the verdict gates: it blocks while the tree's
current digest differs from the recorded `before`. It is cleared for
good by the next accepted submission that carries a `work` intent,
applied by the same fold function as the line outcomes. The verdict
side is specified in `verdict/gates`.

## Implementation map

| Unit | Role |
|---|---|
| `internal/domain/doc/model.go` — `Intent`, the six outcome constants | the intent's shape and the protocol's vocabulary |
| `internal/domain/doc/validate.go` — `intentsGate` | the declaration law, line by line and across the tail |
| `internal/domain/doc/validate.go` — `carrierShapeRefusals`, `carrierRefusals`, `inDocRanges` | the carriers' shape and presence |
| `internal/domain/doc/validate.go` — `postMergeSpans`, `spanHolder` | the post-merge span map the carriers resolve against |
| `internal/domain/journal/journal.go` — `ApplyCarriers`, `LineOutcome` | the declaration applied to the standing; the work intent lifting the hold |
| `internal/application/machine.go` — `treeLockArmed` | the lock's condition |
| `internal/application/machine.go` — `run` | the two measurements and the `tree-lock` record |
| `internal/domain/journal/journal.go` — `TreeLock` | the record's payload |
| `internal/application/windows.go` — `traceBlock` | the outcome and the retelling on the trace page |
