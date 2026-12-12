# The Behaviors — design

## How it is built

### The shape

A behavior is plain data: an id, a one-line name, the author's prose,
the list of claimed line ranges, the list of covered requirement ids
and the list of rows. A row is a command and an expectation; a
command is either a shell line or an argv; an expectation is an exit
code, an output text and a map of file paths to texts — every part
optional, the whole never empty.

### Identities

- A **behavior** is its id: lowercase segments of `[a-z0-9-]` joined
  by single slashes, with no leading or trailing slash.
- A **command** is its canonical bytes. The author's spelling — line
  or list — survives the canonical marshal, which makes a re-spelled
  command a different command.
- A **row's key in the journal** is its behavior's id and the row's
  place in the behavior: `<behavior id>/<index>`. A row's place never
  moves — rows merge in place and append at the end.

### The gates, in their order

For every behavior of the submission: the id's presence, alphabet and
uniqueness; the name; the prose; the claim and row ceilings; every
claim against the tree's real line count; every cover against the
post-merge registry; the presence of rows and of a pinned row; then
every row — the command's presence, the command's uniqueness within
the behavior and against the other behaviors, the expectation's
presence and file ceiling, and every expected file's path.

Two checks live in the application layer because they need the
standing corpus, which the pure rules cannot see:

- **one range, one behavior** — the ranges held by the standing
  behaviors the submission does not list are collected first; every
  submitted claim is refused at its second holder, the holder named;
- **one command, one behavior** — a command held by a standing
  behavior the submission neither lists nor removes refuses the
  submitted row that spells it.

A third application check guards the other direction: a standing
behavior the submission leaves alone must not cover a requirement
this submission retires (`submission/merge`).

### What pins

| Expectation | Pins? |
|---|---|
| `rc` alone | no — an exit code proves only that the command ended |
| `out` empty or absent | no |
| `out: "contains: …"` | no — a substring |
| `out` with other text | yes |
| `files` with every value exact | yes |
| `files` with one `contains: ` value | no |

### The comparison

The comparison is pure: an expectation, the measured exit code and
output, and a function that reads a file. It returns one string per
broken expectation, in the expectation's own terms. The exit code is
always judged; an absent `rc` wants zero. An absent field is not
checked at all. The measured text in a mismatch is cut at eighty
bytes followed by an ellipsis. An expected file that cannot be read
is an honest failure of the row, not an error of the comparison.

### The claimless behavior

A behavior without claims names nothing it stands on, so no
fingerprint of its inputs can exist: its rows are executed on every
run and the state counts them stale unless they are red. Its covers
cover nothing for the verdict, because coverage lives in claimed
lines.

## Implementation map

| Unit | Role |
|---|---|
| `internal/domain/doc/model.go` — `Behavior`, `Row`, `Cmd`, `Expect` | the shapes |
| `internal/domain/doc/validate.go` — the behavior and row gates inside `Validate` | the rules and their refusals |
| `internal/domain/doc/validate.go` — `Pinned`, `hasPinnedRow` | what pins exact bytes |
| `internal/domain/doc/validate.go` — `validID`, `validRequirementID`, `spellRun` | the two id alphabets, the command in a refusal |
| `internal/domain/doc/lines.go` — `ClaimCarries` | a claim against the tree's line count |
| `internal/domain/doc/expect.go` — `Compare`, `match`, `spellMismatch`, `sortedKeys`, `ContainsPrefix` | the comparison, the expected files walked in sorted order |
| `internal/domain/doc/behavior.go` — `MarshalBehavior`, `MarshalRow` | a behavior's and a row's canonical bytes |
| `internal/domain/doc/codec.go` — `Cmd.Key` | the command's identity |
| `internal/application/machine.go` — the claim loop in `handleInbox` | one range, one behavior, the holder named |
| `internal/application/machine.go` — `RunsInUse` resolver | one command, one behavior, across submissions |
| `internal/application/machine.go` — `orphanRequirements` | a claimless behavior's cover covers nothing |
