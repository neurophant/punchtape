# The Knowledge Page — design

## How it is built

The page reads two lists of the standing: the notes, in the order
their submissions arrived, and the lessons, in the order the runs
recorded them.

```
# punchtape knowledge — run <N>
<empty>
no notes yet                                     — when both lists are empty
- [n<i>] (<kind>) <the text>
- [n<i>] (<kind>; refs: <the references, sorted>) <the text>
<empty>
## lesson: <the reason>                          — the reasons in sorted order
- <row key>: runs <red>→<green>
  before:
    <the row's bytes, indented and cut>
  after:
    <the row's bytes, indented and cut>
```

### The cut

A row's canonical bytes are split into lines and shown whole while
they fit in one hundred bytes, each line indented by four spaces. The
first line that does not fit decides the ending: when it is the first
line, or more than half of it fits in the room that is left, it is
shown cut — the cut moved back to a letter's edge — with an ellipsis;
otherwise the row ends with an ellipsis on its last whole line, so a
line is never shown as a fragment mostly hidden.

## Implementation map

| Unit | Role |
|---|---|
| `internal/application/views.go` — `writeKnowledge` | the page |
| `internal/application/views.go` — `indented`, `gap` | the cut and the spacing |
| `internal/domain/journal/journal.go` — `Lesson`, `Standing.Notes`, `Standing.Lessons` | the two lists |
| `internal/application/machine.go` — `lessons` | where a lesson is measured |
