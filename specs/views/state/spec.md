# The State Page Specification

## Purpose

`state.md` is the standing on one page: the machine's answer to "where
does the work stand, and what do I do now". A human opens it and reads
the demands' accounting, the queue, the verdict and its history, one
line a behavior, the tree's open and excluded lines — and at the end
the one instruction. Nothing on the page is judged twice: it is all
placed there for the eye, straight from the standing and the run's one
coverage fact.

## Requirements

### Requirement: The page is headed by the run
The machine SHALL head `state.md` with `# punchtape state — run <N>`.

#### Scenario: The header
- **WHEN** the page renders after a fact-changing run
- **THEN** the first line carries that run's number

### Requirement: The page speaks its lines in one order
The machine SHALL write the page's lines in this order: the demands' accounting, the unresolved lines, the queue, the no-new-words signature, the corpus, the last execution, the submissions, the machine at birth, the verdict line, the verdict history, the deferred orders, one line a behavior, the tree's arithmetic, the two windowed pages by their bytes, and the instruction.

#### Scenario: Reading top down
- **WHEN** a reader opens the page
- **THEN** the words come first, the work after them, the tree last, and the instruction at the end

### Requirement: The demands are accounted on one line
The machine SHALL write `demands: <claimed>/<lines> lines; requirements <standing> standing, <covered> covered; markers: <count>`.

#### Scenario: A half-resolved stream
- **WHEN** four of seven lines are carried by a requirement or a marker
- **THEN** the line begins `demands: 4/7 lines`

#### Scenario: What the page counts as covered
- **WHEN** any behavior's `covers` names a requirement, with claims or without them
- **THEN** the page counts the requirement covered
- **AND** the verdict's gate counts it covered only when a behavior with claims names it

### Requirement: Unresolved lines are named with their reasons
The machine SHALL write `unresolved lines: <the lines, each with its reason>` while any stands.

#### Scenario: A line without an outcome
- **WHEN** the second line of the stream was never declared
- **THEN** the line carries `D2 (no outcome)` among the unresolved

### Requirement: The queue is a fact of the files
The machine SHALL write `queue: submission waiting` while `inbox.yaml` stands and `queue: empty` while it does not.

#### Scenario: A submission in the slot
- **WHEN** a document waits in the slot
- **THEN** the page says so

### Requirement: The standing is counted in plain lines
The machine SHALL write the corpus as `corpus: v<version>, <n> behaviors`, the submissions as `submissions: <a> accepted, <r> refused, <c> completed`, and the origin as `machine at birth: <version>`.

#### Scenario: Three economies apart
- **WHEN** a submission was accepted, one refused and one act completed
- **THEN** the line reads `submissions: 1 accepted, 1 refused, 1 completed`

### Requirement: The last execution is named
The machine SHALL write `executions: last run <N> — <lines> exit <code>` while an execution stands in the journal.

#### Scenario: An execution that ran
- **WHEN** the machine last executed a command for lines `D2` and `D3`
- **THEN** the line reads `executions: last run <N> — D2, D3 exit <code>`

### Requirement: The verdict line carries one standing
The machine SHALL write `verdict: #<n> on v<version>, run <run>, signature <twelve hex digits>` while a verdict stands, followed by exactly one of ` — open (drift since run <witness>)`, ` — standing over <n> uncovered lines` and ` — standing`.

#### Scenario: A clean verdict
- **WHEN** a verdict stands and nothing moved under it
- **THEN** the line ends ` — standing`

### Requirement: The history shows the recent ten
The machine SHALL write the verdict history under `verdict history:`, the ten most recent events one line each, counting the rest above them as `- … and <n> more — see .punchtape/journal`.

#### Scenario: Eleven events
- **WHEN** eleven events stand in the history
- **THEN** one line counts the hidden one and ten lines follow

### Requirement: Deferred orders are listed with their reasons
The machine SHALL write every deferred order under `deferred orders:` as `- <line> — <question> — <reason>`.

#### Scenario: The visible deferral
- **WHEN** an order was deferred
- **THEN** its question and the reason of the deferral stand on the page

#### Scenario: No list for the awaiting
- **WHEN** an order stands awaiting
- **THEN** the page carries no line of its own — its question reaches the human through the next instruction alone

### Requirement: One line a behavior
The machine SHALL write each behavior of the corpus as one line: its id, its rows' count, the shape of its claims, and the rows' standings.

#### Scenario: All green
- **WHEN** a behavior's rows are all green
- **THEN** the line reads `- <id>: <n> rows — <n> green (claims <f> files / <l> lines; digest <twelve hex digits>)`

#### Scenario: Some stale
- **WHEN** a behavior holds stale rows and no red one
- **THEN** the line ends `— <g> green, <s> stale`

#### Scenario: Some red
- **WHEN** a behavior holds a red row
- **THEN** the line ends `— <g> green, <s> stale, <r> RED`

### Requirement: The tree's arithmetic closes the standing
The machine SHALL write the uncovered lines, the excluded files with their reasons, the excluded share, and — when a universe is declared — the files outside it.

#### Scenario: Holes and exclusions
- **WHEN** the tree carries holes and excluded files
- **THEN** the page lists the first ten files of holes as `- <path>: <count> (<ranges>)`, counts the rest, lists each excluded file as `- <path> — <reason>`, and ends `excluded lines: <n> ranges (<p> % of tree)`

#### Scenario: A declared universe
- **WHEN** the zone declares a universe
- **THEN** the page adds `outside the universe: <n> files` and `universe: <inside> of <all> files`

#### Scenario: A tree that will not walk
- **WHEN** the walk fails
- **THEN** the page says `uncovered lines: (tree unreadable: <error>)` and still lands

### Requirement: The two windowed pages are named by their bytes
The machine SHALL write `knowledge: <n> notes, <m> lessons — page <p> bytes (newest <a> notes, <b> lessons), ledger knowledge-all.md <l> bytes` and then `trace: <n> lines — page <p> bytes (newest <k> lines), ledger trace-all.md <l> bytes` — the bytes of the four files as the disk carries them, and the counts of what the windows show.

#### Scenario: The four files
- **WHEN** the two windows and the two ledgers stand
- **THEN** the four sizes equal the files' own bytes
- **AND** the newest counts equal the entries and the blocks on the two windows

#### Scenario: A file that does not stand
- **WHEN** a window or a ledger was never written
- **THEN** its size reads `0 bytes`

### Requirement: The page ends with the instruction
The machine SHALL close the page with the two size lines, an empty line, and `next: <the instruction>`.

#### Scenario: The last line
- **WHEN** a reader reaches the end
- **THEN** the last line is the same instruction the terminal spoke
