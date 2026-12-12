# The Corpus Images — design

## How it is built

### `corpus.yaml`

The standing corpus is turned back into a document — the build
command when one stands, the requirements in the registry's order,
the markers, the exclusions, the open orders, the behaviors in the
corpus's order — and marshaled to canonical bytes. At every run's end
the bytes are compared with the file's; a difference is rewritten.

### The spec pages

```
# <id> — <name>
<empty>
run: <N>
<empty>
## Story
<empty>
<the prose>
<empty>
## Demands
<empty>
- <requirement> (lines <lines>): <prose>
<empty>
## Claims
<empty>
- <range> — <12 hex of the range's digest>
<empty>
## Rows
<empty>
## row <i> — PROOF            — for a row that pins exact bytes
## row <i>                    — for any other row
command: <the command>
exit: <code>                  — when the expectation names rc
stdout: <the text>            — when it names out
file <path>: <the text>       — for each expected file, sorted
proof: <green | stale | red> (<12 hex of the proof, or none>)
<empty>
## Verify
<empty>
- <the command>
```

The page is written for every behavior of the corpus; the directories
its id spells are created on the way. The index is written last.
Then one walk over the spec directory removes every page whose id is
not among the living — the tree is an image of the standing corpus,
nothing else.

A behavior's standing for the index is `green` only when every one of
its rows stands green; with no rows it is `no rows`; otherwise
`not green`.

## Implementation map

| Unit | Role |
|---|---|
| `internal/application/machine.go` — `finish` | the corpus image healed |
| `internal/application/machine.go` — `corpusDoc` | the standing as a document |
| `internal/application/views.go` — `writeSpec` | the index, the pages, the retired pages removed |
| `internal/application/views.go` — `behaviorStatus`, `rowStatus`, `proofShort` | the standings and the proof's short form |
| `internal/application/views.go` — `commandOf`, `expectOf` | a command and an expectation as a human reads them |
| `internal/application/views.go` — `initialViews` | the newborn index |
