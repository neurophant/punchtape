# The Verdict's Gates — design

## How it is built

### The blockers

One function computes every reason the verdict cannot record now. It
returns a list of pairs — the note the report holds and the
imperative the terminal speaks — born together at the single point
each reason is measured, so a reason can neither stand voiceless nor
speak a stale fact. The list is the one priority order every face
consumes: the report prints all the notes, the terminal and the state
page speak the first instruction.

| # | Gate | Measured by |
|---|---|---|
| 1 | the build | the run's red flag |
| 2 | the tree lock | a standing hold whose `before` digest differs from the tree's current digest |
| 3 | the drift | a certified behavior's claims digest moved, and no submission landed after the witness run |
| 4 | the green pins | behaviors without one pinned row green on the current fingerprints |
| 5 | the rows | a corpus not proven — every row green on the current fingerprints |
| 6 | the stream | lines without an outcome or a carrier |
| 7 | the covers | standing requirements named by no claims-carrying behavior's covers |
| 8 | the tree | uncovered lines of the universe |
| 9 | the orders | an order in the state `awaiting` |

Gates four and five read the claims map measured before the execution;
gate three reads the one measured after.

### The close

With an empty list the verdict is built and appended, and the
completion record follows it at once:

- **`n`** — the standing verdict's number plus one.
- **`corpus-version`** — the version the corpus stands at.
- **`signature`** — the seal below.
- **`registry-digest`** — the seal over the registry.
- **`scopes`** — one entry a behavior, in the sorted order of the ids:
  the id and the behavior's claims digest as it stood.
- **`run`** — the run that closed it.

The act is a fact of its own and is counted by its own name. The
completion count and the accepted count are separate economies.

### The two seals

```
signature      = sha256(corpus bytes, then per behavior in corpus order:
                           ∅ id ∅ claims digest)
registry-digest = sha256(canonical bytes of requirements, markers,
                        exclusions and open orders)
```

The signature seals the specification together with the exact tree
state it was pronounced on. The scopes carry the same claims digests
one by one, which is what lets a later run tell that the tree moved
under the verdict (`verdict/drift`).

### A repeated act

Nothing deduplicates the act. Every act that reaches an open gate
list records a verdict with the next number; two acts over an
unchanged corpus leave two records with equal signatures and
different numbers.

## Implementation map

| Unit | Role |
|---|---|
| `internal/application/machine.go` — `closeVerdict` | the empty corpus, the blockers, the records |
| `internal/application/machine.go` — `verdictBlockers`, `verdictBlocker` | the nine gates in their order, note and instruction together |
| `internal/application/machine.go` — `signature`, `registryDigest`, `verdictNumber` | the seals and the number |
| `internal/application/machine.go` — `orphanRequirements` | gate seven |
| `internal/application/machine.go` — `uncoveredLines` | gate eight |
| `internal/application/machine.go` — `unpinnedBehaviors`, `proven`, `countRows` | gates four and five |
| `internal/application/demands.go` — `unresolvedLines` | gate six |
| `internal/application/machine.go` — `judgments`, the `nextInstruction` standing line | the judgments on the standing line |
| `internal/domain/journal/journal.go` — `Verdict`, `VerdictScope`, `Completion` | the records' payloads |
