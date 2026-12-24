# The Trace Specification

## Purpose

`trace.md` is the stream's showcase and the one page built for the
human's audit glance — and it is a window: the newest of the stream
within a fixed number of bytes, the whole of it in the ledger
`trace-all.md`. Each line of the human's words opens its own block at
the left margin with its own text; under it the agent's retelling, and
under that what carries it — the requirement, the behaviors that
answer it with their claims and their proof rows, the marker, the
answer, the execution or the order. Nothing is judged here.
Everything is placed so that the eye can compare the words with what
was made of them.

## Requirements

### Requirement: The page is a window
The machine SHALL head `trace.md` with `# punchtape trace`, carry no run number on it, and hold at most 32000 bytes — the newest lines' blocks that fit, whole, oldest first.

#### Scenario: Lines past the limit
- **WHEN** the stream's blocks together weigh more than the limit
- **THEN** the page carries the newest blocks that fit, each whole
- **AND** the page's bytes stay within the limit

#### Scenario: The newest block alone past the limit
- **WHEN** the newest line's block alone weighs more than the limit
- **THEN** it stands on the page all the same — a page never opens empty

#### Scenario: A page nothing moved
- **WHEN** a run changes only its number
- **THEN** the trace is not rewritten

### Requirement: The ledger carries every line
The machine SHALL write `trace-all.md` headed `# punchtape trace — the whole stream`, with every line's block in the stream's order, whatever the window holds.

#### Scenario: What the window hides
- **WHEN** earlier lines stand outside the window
- **THEN** the ledger carries their blocks with the rest, nothing cut

### Requirement: The pointer names the earlier lines
The machine SHALL open the window's blocks with `… and <n> earlier lines — see .punchtape/trace-all.md` while any line stands outside it, and SHALL write no pointer while none does.

#### Scenario: Earlier lines
- **WHEN** lines of the stream stand outside the window
- **THEN** the pointer stands on the first line under the head, counting them

#### Scenario: The whole stream on the window
- **WHEN** every block fits
- **THEN** the page carries no pointer line

### Requirement: Every line of the stream stands with its text
The machine SHALL write each demand line as the opening of its own block, `D<n> «<the line's text>»`, the blocks in the stream's order.

#### Scenario: The words first
- **WHEN** a reader opens the trace
- **THEN** the human's own words are the first thing under each number

### Requirement: A line without an outcome says so
The machine SHALL write `├─ no intent — unresolved (no outcome)` under a line that carries no declaration.

#### Scenario: A line nobody declared
- **WHEN** no submission declared a line
- **THEN** only the unresolved line stands under it

### Requirement: The retelling stands under the words
The machine SHALL write `├─ intent: <outcome> — «<the retelling>»` under every line that carries a declaration.

#### Scenario: Words beside their meaning
- **WHEN** a line was declared `work`
- **THEN** the outcome and the agent's retelling stand directly under the line

### Requirement: Work and describe lines show their carriers
The machine SHALL write, under a `work` or `describe` line, each requirement whose span carries it as `│  └─ <id> (span <lines>)`, and under each requirement each behavior that covers it with its claims and its pinned rows.

#### Scenario: A line carried and proven
- **WHEN** a `work` line is carried by a requirement a behavior covers
- **THEN** the trace shows the requirement, then the behavior as `│     └─ <behavior> (covers <requirement>)`
- **AND** under it `│        claims: <the ranges>`
- **AND** one line a pinned row: `│        row <i> PROOF: <command> → <standing>`

#### Scenario: A line that lost its carrier
- **WHEN** no requirement carries a declared `work` line
- **THEN** the trace shows `│  └─ (work pending)`

### Requirement: The other outcomes show what carries them
The machine SHALL write under a `mark` line its marker's reason, under an `answer` line the answering text, under an `execute` line the last execution, and under an `ask` line its order and state.

#### Scenario: A marker
- **WHEN** a line was declared `mark`
- **THEN** the trace shows `│  └─ marker (reason: <the reason>)`

#### Scenario: An answer
- **WHEN** a line was declared `answer`
- **THEN** the trace shows `│  └─ answer: <the text>`

#### Scenario: An execution
- **WHEN** the last execution answered this line
- **THEN** the trace shows `│  └─ execution (last): exit <code> — <twelve hex digits of the output's digest>`
- **AND** until one ran, `│  └─ (execute pending)`

#### Scenario: An order
- **WHEN** an order rides the line
- **THEN** the trace shows `│  └─ order (<state>): <the question>`
- **AND** while none stands, `│  └─ (ask pending)`

### Requirement: Only pinned rows are shown
The machine SHALL list under a behavior only its rows that pin exact bytes, each marked `PROOF` with its standing.

#### Scenario: Commentary left out
- **WHEN** a behavior holds rows that pin nothing
- **THEN** the trace does not list them
