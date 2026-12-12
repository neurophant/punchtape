# The Trace Specification

## Purpose

`trace.md` is the stream's showcase and the one page built for the
human's audit glance. Every line of the human's words stands at the
left margin with its own text; under it the agent's retelling, and
under that what carries it — the requirement, the behaviors that
answer it with their claims and their proof rows, the marker, the
answer, the execution or the order. Nothing is judged here.
Everything is placed so that the eye can compare the words with what
was made of them.

## Requirements

### Requirement: The trace is headed by the run
The machine SHALL head `trace.md` with `# punchtape trace — run <N>`.

#### Scenario: The header
- **WHEN** the trace renders
- **THEN** its first line names the run

### Requirement: Every line of the stream stands with its text
The machine SHALL write each demand line as `D<n> «<the line's text>»`, in the stream's order.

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
