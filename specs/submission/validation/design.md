# The Validation — design

## How it is built

### The rule set is one function with the world handed to it

The whole rule set is a pure function: it takes the document and a
bundle of resolvers — questions about the standing world the rules
cannot see on their own — and returns the list of refusals. A nil
bundle skips every question that needs one, which is how the
completion act's shape is judged without a world. The application
layer builds the bundle from the journal's standing:

| Question | Answered from |
|---|---|
| does this behavior or requirement stand? | the standing corpus, before the merge |
| does this requirement stand after the merge? | the preview registry |
| what text does this demand line carry? | the run's numbered universe, bounded by its count |
| how many lines does this file carry? | the file on the disk, read directly |
| is this law printed? | the contract's own law headers |
| does this range name an uncovered line? | the tree's line counts against the post-merge claims |
| does a marker, an order or an exclusion stand here? | the standing registry |
| which lines must the intents declare? | the stream's unjournaled tail |
| which outcome does this line already carry? | the standing line outcomes |
| who holds this command? | the standing behaviors the submission leaves alone |

### The order, in one run

1. The normalization error, when the document did not decode.
2. The completion act's shape, when the document is one.
3. The demand spellings that run past the stream — a marker's lines, a
   remove key, an order's demand — answered ahead of the merge keys
   and the orders' stamps, which parse them.
4. A new order's spelled birth size — answered ahead of the stamp,
   which writes the machine's own size over the list.
5. The pure rule set, in its fixed order.
6. The held claims, the hanging covers and the closing of orders —
   the three rules that need the standing corpus.

Every step appends to one list; a non-empty list is the refusal.

### What a refusal does

The refusal is the machine's own fact and the journal comes first: the
record is appended, then the refused count rises in memory, then the
report is rewritten as the list, then the state page is rewritten
over the standing corpus with the refusal's instruction. A page that
cannot land never eats the fact. The run then ends through its usual
last steps, and the document stays in the slot.

### The law ids

The refusal vocabulary is six constants, one per cited law. The
contract prints eight; `law:done` and `law:your-tree` state what the
machine itself does at the verdict and at execution, and no field of
a document is refused in their name. A reference in a note or an
exclusion, by contrast, may name any of the eight: the resolver reads
the ids from the contract's own lines that begin `law:`.

What each of the six closes:

| Law | The refusals it closes |
|---|---|
| `law:document` | the document's shape: the decoder's line; the completion act's shape; the spellings that run past the stream; the id and the name of a requirement, a marker's reason, the id and the name of a behavior; a `remove` key; a `build` left empty; a demand spelling or a line range that does not parse or names no line of the stream; a list over its ceiling; a behavior without rows, a row without a command or without an expectation, a command twice in one behavior, a row expecting more files than the ceiling; a cover naming no requirement, here or in a standing behavior |
| `law:demand` | the stream's own rules: an intent's lines, outcome, prose and carriers; the new lines left without an outcome; a requirement without lines or without prose; a marker's empty lines, and a line both a demand and not |
| `law:paths` | an expected file's path that is not relative to the working root |
| `law:claims` | a claim the tree does not carry and a claim another behavior holds; an exclusion whose range is not a line range |
| `law:proof` | a behavior without a pinned row; a command that is already the proof of another behavior |
| `law:candor` | the judgment left unexplained: the narrative; a requirement's `refines`; an exclusion's empty reason, a range that names no uncovered line, and its empty or unresolving references; an order's demand, question, state, birth size, reason and closing; the mandate; a note's kind, text and references; a behavior's prose |

## Implementation map

| Unit | Role |
|---|---|
| `internal/domain/doc/validate.go` — `Validate` | the whole rule set, in order |
| `internal/domain/doc/validate.go` — `Refusal`, `Refusal.Error` | the one line: field, fact, law |
| `internal/domain/doc/validate.go` — `Resolvers` | the questions the rules ask of the world |
| `internal/domain/doc/validate.go` — the six `Law…` constants | the cited vocabulary |
| `internal/domain/doc/validate.go` — `listCeilings` | the registry lists' bound |
| `internal/domain/doc/validate.go` — `resolveRanges`, `demandStands`, `withinOf` | a line reference against the stream and its count |
| `internal/domain/doc/validate.go` — `ValidOutcome`, `validOutcome` | the six outcomes, one spelling everywhere |
| `internal/domain/doc/validate.go` — `fileLinesOf`, `refusalAt` | the file-line question handed on; the refusal builder for one field |
| `internal/domain/doc/validate.go` — `BirthSizeRefusals` | a new order's spelled birth size, refused ahead of the stamp |
| `internal/application/machine.go` — `demandLine` | a line's own text from the run's numbered universe |
| `internal/application/machine.go` — `handleInbox` | the fork: decode, act, stream bounds, the birth size, rules, the three standing rules |
| `internal/application/machine.go` — `orderPairStands` | whether an order's pair stands in the registry |
| `internal/application/machine.go` — `streamRangeRefusals` | the spellings past the stream |
| `internal/application/machine.go` — the refusal branch of `run` | the record, the count, the report, the state, the exit |
| `internal/application/machine.go` — `refusalList` | the refusals as one error value |
| `internal/application/canon/canon.go` — `LawIDs` | the printed law ids |
| `internal/application/machine.go` — `lawPrinted` | whether a cited law is printed |
| `internal/application/views.go` — `reportRefusals` | the report as the refusal list |
