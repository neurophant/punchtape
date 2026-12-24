# The Registry — design

## How it is built

### The four parts and their keys

| Part | Field of the document | Merge key | Refused by the law |
|---|---|---|---|
| requirement | `requirements` | the id | `law:demand` for lines and prose; `law:candor` for a lost parent |
| marker | `not-a-requirement` | the fold of its lines | `law:demand` |
| exclusion | `uncovered-lines` | the range | `law:claims` for the range's shape; `law:candor` for the reason |
| order | `open` | demand and question | `law:candor` |

The registry keeps the requirements in a map with a separate list of
their ids in first-seen order — the order every face prints them in.

### The merge, one law for every list

Removals retire their standing parts first. Then each submitted part
merges by its key: a key that already stands replaces its part whole,
a new key is appended, and a part the submission does not list stands
untouched. There is no replace-whole list and no difference between an
absent list and an empty one.

A marker's key is not its spelling but its line set: the lines are
parsed to numbers, sorted and spelled back in the range grammar, so
`D3, D4` and `D4, D3` are one marker.

### The marker conflict

A line is either a demand or not. The check reads the post-merge span
map — the submission's requirements in document order, then the
standing ones in registry order — and refuses a marker whose line the
first claiming requirement already holds, naming that requirement.

### The exclusion's gate

An exclusion must mark at least one real hole. The machine reads the
file's current line count: a range that starts past the file's end
marks nothing; a range that overruns the file's end is judged over
the lines the file really carries. Then it closes the lines the
post-merge claims hold and the lines the machine itself holds, and
asks whether one line remains. A file the tree does not carry yet is
judged as spelled — the submission's own rows may create it.

### Orders

An order's birth size is the number of stream lines the chain journals
with the submission that first lists the pair — the stream's size as
that submission leaves it, the lines it carries itself included: none
of them arrived after the order, so none of them is the human's later
answer. It is the floor of the closing law: only lines above it can
close the order. A repeated pair always answers with its standing
birth size. A new pair that spells one is refused before the stamp:
the field is the machine's own fact, and past the stamp an honest
order and a forged one read alike. The fold keeps the size each
journaled order carries — the fact the stamp wrote at the acceptance.

The closing law runs only for an awaiting order that this submission
retires (a remove key naming its line) or relists out of `awaiting`.
The law holds when some line above the birth size is both occupied —
by a requirement's span or a marker's, standing or submitted, or by
an `answer` or `execute` intent of this document — and cited by a
`decision` note of this document whose reference is that single line.
A refused close names its two lines: the one that was the stream's
last when the order was born and the first that would close it.

### Notes

A note is data the machine stores, orders and prints, nothing more.
Its references are checked once, against the whole standing world:
the stream's lines, the requirements and behaviors that stand, a line
range the tree carries, and the law ids the contract prints.

## Implementation map

| Unit | Role |
|---|---|
| `internal/domain/doc/model.go` — `Requirement`, `Marker`, `Exclusion`, `OpenOrder`, `Registry`, `Note` | the parts' shapes |
| `internal/domain/doc/validate.go` — the requirement, marker, exclusion, order and note gates inside `Validate` | every part's law |
| `internal/domain/doc/validate.go` — `notesGates`, `refResolves`, `noteKinds` | the note's shape and its references |
| `internal/domain/doc/validate.go` — `spanHolder` | the requirement a conflicting marker's line is named by |
| `internal/domain/doc/validate.go` — `BirthSizeRefusals` | a new order's spelled birth size, refused by its field ahead of the stamp |
| `internal/domain/doc/merge.go` — `MergeRegistry`, `ParseRemovals`, `dropMarkersOn`, `dropOrdersOn`, `dropExclusions` | removals first, then the merge by key |
| `internal/domain/doc/merge.go` — `mergeByKey`, `MarkerKey`, `mergeMarkers`, `mergeExclusions`, `mergeOrders`, `orderKey` | the one merge law and the three keys |
| `internal/domain/journal/journal.go` — `StampOpen`, `stampOrders` | an order's birth size: the stamp at the acceptance, the same law in the fold |
| `internal/application/machine.go` — `askCloseRefusals`, `orderLineNumber` | the closing law |
| `internal/application/machine.go` — `orderPairStands` | whether an order's pair stands in the registry |
| `internal/application/machine.go` — `Hole` | whether a range names an uncovered line |
| `internal/application/machine.go` — `streamRangeRefusals` | an order's demand past the stream, refused ahead of the merge |
| `internal/application/demands.go` — `markedSet` | marked lines as a set |
| `internal/application/views.go` — the deferred orders block of `writeState` | the visible deferral |
