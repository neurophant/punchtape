# The Knowledge Page — design

## How it is built

The knowledge arrives as the journal's records carry it, in their
order: a submission record yields its notes, numbered `n1…` by
arrival; a run record yields its lessons. One arrival is one entry —
a note's line or a lesson's block — and the entries are read once for
both pages: the ledger `knowledge-all.md` and the window
`knowledge.md`.

```
# punchtape knowledge                                 — the window
# punchtape knowledge — every note and lesson         — the ledger
<empty>
no notes yet                                          — when nothing stands, on both pages
… and <n> earlier notes and <m> earlier lessons — see .punchtape/knowledge-all.md   — the window, while entries stand outside it
- [n<i>] (<kind>) <the text>
- [n<i>] (<kind>; refs: <the references, sorted>) <the text>
<empty>
## lesson: <the reason>                               — the reasons in sorted order
- <row key>: runs <red>→<green>
  before:
    <the row's bytes, indented and cut>
  after:
    <the row's bytes, indented and cut>
```

### The ledger

Every note as its line, then every lesson under the heading of its
reason — the whole knowledge, whatever the window holds.

### The window

The window takes the newest whole entries that fit in 32000 bytes
under its head and its pointer line, oldest shown first; the newest
entry stands even when it alone exceeds the limit — a page never
opens empty. The pointer's bytes are the page's too: a block is
taken only when it and the pointer naming the entries it would hide
both fit. The pointer only shrinks as more entries join, so the page
never grows past the limit.

A lesson is priced under a heading of its own — the most it can cost
the page — though the page groups the lessons of one reason under one
heading; the notes cost exactly their lines. The shown entries keep
the page's own order: the notes as lines in their arrival order, then
the shown lessons grouped by reason.

The pointer stands on the first line under the head while any entry
stands outside the window, and names the notes and the lessons it
hides apart.

### The cut

A row's canonical bytes are split into lines and shown whole while
they fit in one hundred bytes, each line indented by four spaces. The
first line that does not fit decides the ending: when it is the first
line, or more than half of it fits in the room that is left, it is
shown cut — the cut moved back to a letter's edge — with an ellipsis;
otherwise the row ends with an ellipsis on its last whole line, so a
line is never shown as a fragment mostly hidden.

### Writing

Both pages are composed in memory and compared with the files' bytes;
only a difference is written. Neither head carries the run number: a
run that moved only its number leaves both files as they stand. The
ledger lands first, then the window that points to it.

## Implementation map

| Unit | Role |
|---|---|
| `internal/application/windows.go` — `writeKnowledge` | the two pages written |
| `internal/application/windows.go` — `knowledgePages` | the ledger's bytes, the window's bytes and the counts the window shows |
| `internal/application/windows.go` — `knowledgeEntries` | the arrivals in the journal's order |
| `internal/application/windows.go` — `knowledgeLedger`, `knowledgeWindow`, `knowledgeEntry`, `lessonsOf` | the two pages composed |
| `internal/application/windows.go` — `noteLine`, `lessonEntry`, `lessonBlock`, `writeLessonsGrouped` | a note's line, a lesson's entry and its price, the lessons under their reasons |
| `internal/application/windows.go` — `windowed`, `pageWindow`, `knowledgeHead`, `knowledgeAllHead`, `noKnowledge` | the window's arithmetic, its limit and its heads |
| `internal/application/windows.go` — `indented`, and `views.go`'s `gap` | the cut and the spacing |
| `internal/application/views.go` — `writeIfChanged` | a page written whole, only on a difference |
| `internal/application/machine.go` — `run` | where the two pages land, before the state page |
| `internal/domain/journal/journal.go` — `Record.Submission.Notes`, `Record.Run.Lessons` | the arrivals |
| `internal/domain/journal/journal.go` — `Lesson`, `Standing.Notes`, `Standing.Lessons` | the lesson and the totals the state page counts |
| `internal/domain/zone/zone.go` — `KnowledgeFile`, `KnowledgeAllFile` | the two names |
