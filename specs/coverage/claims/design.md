# The Claims — design

## How it is built

### The one parser

A range is cut at its first colon. The left part must satisfy the
path law. The right part is cut at a dash — exactly one is required —
and each side must be a plain decimal number from one up: no sign, no
leading zeros. The first must not exceed the last. One error text
serves every fault: `"<text>" is not a line range path:first-last`.
The same parser serves claims, exclusions, remove keys and the
machine's own held lines.

### The range digest

A file's bytes are walked once to find where each line starts. The
digest is taken over the byte slice from the first line's start up to
and including the last line's newline. A file shorter than the range,
or missing, spells `absent`.

### The coverage arithmetic

One pure function takes the claims, the exclusions, the ranges the
machine itself holds and the walk's file list, and answers a coverage
value. It builds three sets of `(file, line)` pairs — claimed,
excluded, machine-held — from the ranges that parse and name a file
of the universe, each range cut to the file's real line count. Then,
for every line of every counted file, it counts:

| The line is | Effect |
|---|---|
| machine-held | nothing — skipped before any count |
| claimed or excluded | the universe grows by one, the claimed count grows by one |
| both claimed and excluded | as above, and the excluded-lines count grows by one |
| none of these | the universe grows by one, and the line is open |

The open lines of a file become maximal ranges. The files that stood
outside the universe wholesale are returned with their reasons,
sorted by path.

A file that is outside the universe or carries no line is not in the
function's line map at all, so a range naming it holds nothing.

### The excluded share

The share is `100 × excluded lines ÷ universe size`, integer division,
and zero for an empty tree.

### Two spellings of a hole

A file's holes are spelled as a count and its ranges; a range of one
line is spelled as its number. The state page and the ledger join
path and count with a colon and a space, the verdict's note with a
space alone. The state page caps its list at ten files, the ledger is
uncapped, and the verdict's note caps at ten and counts the rest.

### The run's one coverage fact

The coverage is computed once per run, from one walk, and shared by
the verdict's totality gate, the state page, the hole ledger and the
exclusions proposal.

## Implementation map

| Unit | Role |
|---|---|
| `internal/domain/fprint/lines.go` — `ParseLineRange`, `lineNo` | the one parser |
| `internal/domain/fprint/lines.go` — `LineRangeDigest`, `offsetOf` | the range digest |
| `internal/domain/fprint/lines.go` — `LineCoverage`, `maximalRanges`, `Coverage`, `Range`, `FileExclusion` | the arithmetic |
| `internal/domain/fprint/fprint.go` — `AbsentDigest` | the spelling of a missing range |
| `internal/application/machine.go` — `coverage` | the run's one coverage fact |
| `internal/application/machine.go` — `uncoveredLines`, `treeHoles` | the verdict's note, the hole count |
| `internal/application/machine.go` — `Hole` | whether a range names an uncovered line — the exclusion's gate |
| `internal/application/views.go` — `spellHoles`, `excludedShare` | the spellings and the share |
