# The Knowledge Page Specification

## Purpose

`knowledge.md` is where what was said and what was learned
accumulates. It carries the author's notes — directives, decisions,
exclusions, lessons and work, each exactly once, numbered, with its
references — and the machine's own lessons: every red a run fixed,
grouped by the reason it was red, with the row's bytes before and
after. The notes are never interpreted; the lessons are never written
by a model. Both are placed there to be read later, by a person or by
a fresh session that knows nothing of this one.

## Requirements

### Requirement: The page is headed by the run
The machine SHALL head `knowledge.md` with `# punchtape knowledge — run <N>`.

#### Scenario: An empty page
- **WHEN** no note and no lesson stands
- **THEN** the page reads `no notes yet`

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
