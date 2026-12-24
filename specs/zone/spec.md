# The Zone Specification

## Purpose

The zone is the one directory the machine owns: `.punchtape`, at the
root of the working tree. Everything the machine reads or writes is a
file of this layout or a file of the tree under a root-relative path.
This capability states the layout — which files stand in the zone and
whose hand writes each — the law every path obeys, the scratch that
never outlives a run, and the one record the machine keeps outside
the zone: its marked block in the working root's `AGENTS.md`.

## Requirements

### Requirement: The zone is one named directory
The machine SHALL own exactly one directory, named `.punchtape`, standing in the working root.

#### Scenario: The tree walk never enters a zone
- **WHEN** the machine walks the working tree
- **THEN** every directory named `.punchtape`, wherever it stands, is skipped whole

### Requirement: The zone carries three kinds of files
The zone SHALL hold teaching pages the machine writes, slots that only the human or the agent writes, and generated images the machine writes from its journal.

#### Scenario: The teaching pages
- **WHEN** a zone stands
- **THEN** it carries `contract.md`, `template.yaml` and `reference.md`, written by the machine from its canon

#### Scenario: The slots
- **WHEN** a zone stands
- **THEN** the files `demands.md`, `inbox.yaml`, `universe` and `env` are the human's and the agent's to write, and the machine only reads them

#### Scenario: The generated images
- **WHEN** a zone stands
- **THEN** `corpus.yaml`, `state.md`, `report.md`, `trace.md`, `trace-all.md`, `knowledge.md`, `knowledge-all.md`, `holes.md`, `exclusions-proposal.yaml` and the `spec` directory are the machine's, and each is an image of the journal

#### Scenario: The machine's own service files
- **WHEN** a zone stands
- **THEN** `journal` with its objects, `cache`, `tmp` and `run.lock` belong to the machine alone

### Requirement: The machine writes whole files
The machine SHALL write every file of its own in one action — a temporary file beside the target, then a rename — so that a reader at any moment sees either the whole old content or the whole new one.

#### Scenario: A view under a reader's eye
- **WHEN** the machine rewrites `state.md` while an editor holds it open
- **THEN** no reader ever observes a half-written page

#### Scenario: Permissions of the machine's files
- **WHEN** the machine creates a file or a directory
- **THEN** the file carries the owner-only permission and the directory the owner's read, write and enter with group and others allowed to read and enter

### Requirement: The teaching pages stay current with the canon
The machine SHALL refresh `contract.md`, `template.yaml` and `reference.md` at the end of every run, writing a page only when its bytes differ from what the canon carries.

#### Scenario: A zone taught by an older machine
- **WHEN** the machine's canon differs from a teaching page's bytes
- **THEN** the page is replaced by the canon's text at the end of the run

#### Scenario: Nothing to do
- **WHEN** every teaching page already carries the canon's bytes
- **THEN** no file is touched

### Requirement: Paths are relative to the working root
The machine SHALL accept a path only as a slash path relative to the working root, and SHALL refuse an empty path, a path holding a NUL byte, a leading slash, a backslash, and any empty, `.` or `..` segment.

#### Scenario: A legal path
- **WHEN** a path is spelled `src/tool/main.go`
- **THEN** the machine reads it as that file of the working tree

#### Scenario: An escaping spelling
- **WHEN** a path is spelled `/etc/passwd`, `../neighbor/file`, `a//b`, `a/./b` or `a\b`
- **THEN** the machine refuses it with the fact `path must be relative to the working root`

#### Scenario: Where the law reaches
- **WHEN** a line range of a claim or an exclusion, an expected file of a row, or a line of the universe is spelled
- **THEN** the same law judges it

### Requirement: The scratch never outlives a run
The machine SHALL remove the zone's `tmp` directory whole at the end of every run and after every verify call.

#### Scenario: A row leaves files behind
- **WHEN** a row wrote files under `.punchtape/tmp`
- **THEN** they are gone when the run ends

#### Scenario: The writer creates its scratch
- **WHEN** a row wants scratch space
- **THEN** it creates `.punchtape/tmp` itself before writing into it

### Requirement: The root's AGENTS.md carries the machine's block
The machine SHALL ensure, at the end of every run, that the working root's `AGENTS.md` carries a block bounded by the markers `<!-- punchtape -->` and `<!-- /punchtape -->`, holding exactly one paragraph.

#### Scenario: The block's content
- **WHEN** the block stands
- **THEN** between the markers lies exactly: ``punchtape owns this repo's work: run `punchtape` (no arguments) and read `.punchtape/state.md` for the standing and the next step. The laws live in `.punchtape/contract.md`; the document's shape in `.punchtape/template.yaml`; submissions go to `.punchtape/inbox.yaml`; the last run's facts are in `.punchtape/report.md`.``

#### Scenario: A root without the file
- **WHEN** the working root carries no `AGENTS.md`
- **THEN** the machine creates it holding the block alone

### Requirement: The block stands first
The machine SHALL place the block as the file's first lines: the opening marker, the paragraph, the closing marker, one empty line, and then the file's own text with its empty edge lines dropped and exactly one newline at its end.

#### Scenario: A foreign file
- **WHEN** `AGENTS.md` carries no marker at all
- **THEN** the machine writes the block above the file's text, separated by one empty line
- **AND** not one byte of the text below changes

#### Scenario: A block found lower
- **WHEN** the file carries exactly one whole pair of markers below its first lines
- **THEN** the machine moves the block to the top
- **AND** keeps the text that stood above it and the text that stood below it, in their order, behind one empty line under the block

#### Scenario: An unchanged file
- **WHEN** the file already carries exactly the bytes the machine would write
- **THEN** the machine touches nothing

### Requirement: Damaged markers are refused, never guessed
The machine SHALL refuse a run whose `AGENTS.md` carries a marker without its pair, a closing marker ahead of the opening one, or more than one pair.

#### Scenario: A lone marker
- **WHEN** the file spells one opening marker and no closing one, or the reverse
- **THEN** the machine prints `punchtape: AGENTS.md carries damaged punchtape markers — a marker without its pair, the pair out of order, or more than one pair — the machine does not guess`
- **AND** exits with code 1

#### Scenario: Two pairs
- **WHEN** the file spells the pair twice
- **THEN** the machine refuses the same way

### Requirement: The block's lines are the machine's own
The machine SHALL count the block's lines — from the opening marker's line through the closing marker's line, and the one empty line after them when it stands — nowhere in the coverage of the tree.

#### Scenario: The block is never a hole
- **WHEN** the tree's uncovered lines are computed
- **THEN** the block's lines are neither a hole, nor a claimed line, nor part of the tree's size

### Requirement: A block that cannot land fails loudly
The machine SHALL answer an `AGENTS.md` it cannot read or rewrite with one error line and exit 1.

#### Scenario: An unwritable root
- **WHEN** the block differs from the file and the file cannot be written
- **THEN** the machine prints `punchtape: <error>` and exits 1
