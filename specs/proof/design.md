# The Proof — design

## How it is built

### The three inputs

```
proof = sha256(row bytes ∅ claims digest ∅ environment hash)
```

`∅` is a NUL byte.

- **The row's bytes** are the row's canonical YAML — its command and
  its expectation. Any edit to either moves the proof.
- **The claims digest** is the SHA-256 of the behavior's claims as
  sorted `range=digest` lines joined by newlines. A range's digest is
  the SHA-256 of its own slice of the file, or the word `absent` when
  the file is gone or the range runs past it. Every claimed file is
  read at most once per computation, straight from the disk.
- **The environment hash** is the fingerprint of what the command
  sees (`execution/environment`).

### Staleness

For every row of the corpus the machine asks one question: does a
recorded fact stand for the key, is its proof equal to the proof
computed now, does the behavior carry claims, and is this an ordinary
run? A "no" to any of the four is stale. The stale rows form the
run's queue; the others are not touched at all — their command is not
even spelled.

### Proven, in two sizes

A **behavior** is proven by one green pinned row on the current
fingerprints — a row whose expectation pins exact bytes, whose fact is
green, and whose proof recomposes. The **corpus** is proven when every
row is green on the current fingerprints. The two gates are separate
because a behavior can hold green rows that all pin nothing: green
over an unpinned behavior is not coverage.

### Two maps of claims

The run computes the claims map once before the execution and once
after. A row may lawfully edit a file its behavior claims. The proofs
are judged against the first map — the tree as the run found it, the
one the row's inputs were measured against — while the verdict's
drift question and the state page's digests read the second, the tree
as the run left it.

### The fact

A row's fact carries the key, the digest of the row's canonical
bytes, the status, the exit code, the broken facts when red, and the
proof the fact stands on. The digest of the row's bytes is also the
index into the journal's row-bytes table, which is how a lesson shows
the row as it was (`run`).

## Implementation map

| Unit | Role |
|---|---|
| `internal/domain/fprint/fprint.go` — `Proof` | the proof's bytes |
| `internal/application/machine.go` — `claimsFactsOf`, `claimsMap`, `claimsFacts`, `claimRange` | the claims digest and each range's digest |
| `internal/application/machine.go` — `executeStale` | the staleness question and the queue |
| `internal/application/machine.go` — `greenPin`, `unpinnedBehaviors` | a behavior proven by a green pinned row |
| `internal/application/machine.go` — `proven` | the corpus proven |
| `internal/application/machine.go` — `run` | the two maps, the proofs on the first |
| `internal/domain/journal/journal.go` — `RowFact` | the fact |
| `internal/domain/fprint/lines.go` — `LineRangeDigest` | a range's digest |
| `internal/domain/fprint/lines.go` — `ShortDigest` | the twelve-hex spelling the faces print for the eye; the machine compares the whole digests |
