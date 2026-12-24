# The Knowledge Page Specification

## Purpose

`knowledge.md` is where what was said and what was learned
accumulates, and it is a window: the newest of it, within a fixed
number of bytes. It carries the author's notes — directives,
decisions, exclusions, lessons and work, each exactly once, numbered,
with its references — and the machine's own lessons: every red a run
fixed, grouped by the reason it was red, with the row's bytes before
and after. What the window cannot hold stands whole in the ledger
`knowledge-all.md`, and the window says so in one line. The notes are
never interpreted; the lessons are never written by a model. Both are
placed there to be read later, by a person or by a fresh session that
knows nothing of this one.

## Requirements

### Requirement: The page is a window
The machine SHALL head `knowledge.md` with `# punchtape knowledge`, carry no run number on it, and hold at most 32000 bytes — the newest notes and lessons that fit, whole, the notes as lines and then the lessons grouped by their reason.

#### Scenario: An empty page
- **WHEN** no note and no lesson stands
- **THEN** the window and the ledger both read `no notes yet`

#### Scenario: Entries past the limit
- **WHEN** the notes and the lessons together weigh more than the limit
- **THEN** the page carries the newest entries that fit, each whole
- **AND** the page's bytes stay within the limit

#### Scenario: The newest entry alone past the limit
- **WHEN** the newest note or lesson alone weighs more than the limit
- **THEN** it stands on the page all the same — a page never opens empty

### Requirement: The ledger carries every note and lesson
The machine SHALL write `knowledge-all.md` headed `# punchtape knowledge — every note and lesson`, with every note as its line and then every lesson grouped by its reason, whatever the window holds.

#### Scenario: What the window hides
- **WHEN** earlier entries stand outside the window
- **THEN** the ledger carries them with the rest, nothing cut

### Requirement: The pointer names what stands earlier
The machine SHALL open the window's entries with `… and <n> earlier notes and <m> earlier lessons — see .punchtape/knowledge-all.md` while any entry stands outside it, and SHALL write no pointer while none does.

#### Scenario: Earlier entries
- **WHEN** notes and lessons stand outside the window
- **THEN** the pointer stands on the first line under the head, counting the notes and the lessons apart

#### Scenario: Everything on the window
- **WHEN** every entry fits
- **THEN** the page carries no pointer line

### Requirement: Every note stands exactly once
The machine SHALL write each accepted note as one numbered line, in the order its submission arrived.

#### Scenario: A note without references
- **WHEN** a note carries no reference
- **THEN** its line reads `- [n<i>] (<kind>) <the text>`

#### Scenario: A note with references
- **WHEN** a note carries references
- **THEN** its line reads `- [n<i>] (<kind>; refs: <the references, sorted>) <the text>`

### Requirement: Lessons are grouped by their reason
The machine SHALL write every lesson under a heading `## lesson: <the reason>`, the reasons in sorted order, each lesson as one entry naming its row and its two runs.

#### Scenario: One reason, two lessons
- **WHEN** two lessons share a reason
- **THEN** they stand together under one heading

#### Scenario: The entry
- **WHEN** a lesson is written
- **THEN** it reads `- <row key>: runs <red>→<green>` with the row's bytes before under `before:` and after under `after:`

### Requirement: A row's bytes are shown whole while they fit
The machine SHALL indent a lesson's row bytes by four spaces and SHALL cut them at one hundred bytes, on a letter's edge, with an ellipsis on the last line shown.

#### Scenario: A short row
- **WHEN** a row's bytes fit within the bound
- **THEN** every line of the row is shown

#### Scenario: A long line
- **WHEN** the first line past the bound has more than half of it inside the bound
- **THEN** that line is shown cut, with `…` at its end

#### Scenario: A line mostly outside
- **WHEN** the first line past the bound has half or less of it inside
- **THEN** the row ends with `…` on its last whole line instead
