# The Claims Specification

## Purpose

Coverage lives in claimed lines, never in globs. A claim is one exact
range of lines of one file, and it belongs to one behavior: the
behavior stands on those bytes, and the bytes feed its proof. This
capability is the one spelling of a range, the digest of a range's
own bytes, and the arithmetic that answers the verdict's largest
question — is every line of the universe either claimed by a
behavior, crossed out by a loud exclusion, or held by the machine
itself, or is there a hole?

## Requirements

### Requirement: A range has one spelling
The machine SHALL read a line range only as `path:first-last` — a root-relative path, two plain decimal line numbers from one up, the first not greater than the last.

#### Scenario: A range that parses
- **WHEN** a range is spelled `src/tool.go:12-48`
- **THEN** the machine reads the path, the first line and the last line

#### Scenario: A range of another shape
- **WHEN** a range has no colon, no dash, a leading zero, a zero line, or a last line below the first
- **THEN** the machine answers `"<text>" is not a line range path:first-last`

### Requirement: A range has its own digest
The machine SHALL digest a claimed range as the SHA-256 of the file's bytes from the first line's start through the last line's end, exactly as they stand.

#### Scenario: A changed line
- **WHEN** one byte inside a claimed range changes
- **THEN** the range's digest changes

#### Scenario: A changed line outside
- **WHEN** a line outside the claimed range changes
- **THEN** the range's digest stands

#### Scenario: A range that no longer exists
- **WHEN** the claimed file is gone, or the range runs past the file's lines
- **THEN** the range's digest is spelled `absent` — absence is a fact the proof must see

### Requirement: Coverage is set arithmetic over lines
The machine SHALL account the universe line by line: a line held by a behavior's claim is claimed, a line held by a loud exclusion counts as claimed and as excluded, a line the machine itself holds counts nowhere, and every other line is a hole.

#### Scenario: A fully covered tree
- **WHEN** every counted line is claimed, excluded or held by the machine
- **THEN** the tree carries no hole

#### Scenario: A line both claimed and excluded
- **WHEN** one line is held by a claim and by an exclusion
- **THEN** it counts as claimed and among the excluded lines

### Requirement: Holes are aggregated to maximal ranges
The machine SHALL group each file's uncovered lines into maximal ranges — adjacent numbers merge, every gap cuts.

#### Scenario: Two islands
- **WHEN** a file's uncovered lines are 1 to 3 and 7
- **THEN** its holes are the ranges `1-3` and `7`

### Requirement: What holds nothing
The machine SHALL let a range that does not parse, a range past a file's own lines, and a range naming a file outside the universe hold nothing — the lines they name stay honest holes.

#### Scenario: A claim wider than its file
- **WHEN** a claim's last line runs past the file's end
- **THEN** the lines the file really carries are covered and nothing more is promised

### Requirement: The excluded share is a whole percent
The machine SHALL print the excluded lines' share of the tree as one hundred times their count over the universe's size, in whole percent, and zero for an empty tree.

#### Scenario: The judgment line
- **WHEN** a verdict's standing line is spoken
- **THEN** it carries `<n> % of the tree excluded`

### Requirement: Holes are spelled per file
The machine SHALL spell one file's holes as a count and its ranges, a single line without a dash — `path: 31 (1-31)` on the state page and the hole ledger, `path 31 (1-31)` in the verdict's note.

#### Scenario: The first ten files
- **WHEN** more than ten files carry holes
- **THEN** the state page lists the first ten and says `… and <n> more files — see .punchtape/holes.md`
- **AND** the hole ledger lists every file

### Requirement: An uncovered line holds the verdict
The machine SHALL block every verdict while the tree carries one uncovered line.

#### Scenario: The blocker
- **WHEN** the completion act meets a hole
- **THEN** the report says `verdict: not yet — uncovered lines: <the files spelled>`
- **AND** the instruction reads `<n> uncovered lines — submit their claims or loud exclusions to <inbox.yaml>`

### Requirement: A standing verdict lives over holes
The machine SHALL let a recorded verdict stand while lines that were covered when it was recorded later become holes, naming it on the state page.

#### Scenario: A file grew after the verdict
- **WHEN** lines are added to the tree after a verdict
- **THEN** the state page says the verdict is `standing over <n> uncovered lines`
- **AND** a new verdict still demands every hole closed

### Requirement: The machine holds its own lines
The machine SHALL treat the lines of its `AGENTS.md` block as its own in the arithmetic: held ahead of every claim, counted in no total.

#### Scenario: The block in a counted tree
- **WHEN** the whole tree is the universe
- **THEN** the block's lines are neither claimed nor holes nor part of the tree's size

### Requirement: The machine drafts the exclusions
The machine SHALL write every standing hole as a ready exclusion with an empty reason and no references, for the author to fill or drop.

#### Scenario: The proposal
- **WHEN** holes stand after a run
- **THEN** `exclusions-proposal.yaml` lists each hole range with `reason: ''` and `refs: []`
