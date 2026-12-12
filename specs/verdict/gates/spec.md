# The Verdict's Gates Specification

## Purpose

Done is not something the agent says — it is something the machine
records. The completion act is the bare door: `done: true`, nothing
else. Behind the door stand nine gates, and the verdict is recorded
only when all nine stand open. This capability is the gates and their
one order, what each names when it is shut, the record a verdict
leaves in the journal and the seal it carries over exactly what
passed.

## Requirements

### Requirement: The act is the only door to a verdict
The machine SHALL record a verdict only on a run that carries the completion act.

#### Scenario: A green corpus and no act
- **WHEN** the corpus is all green and the slot is empty
- **THEN** no verdict is recorded, and the instruction asks for the act

### Requirement: The corpus must not be empty
The machine SHALL refuse a verdict over a corpus without behaviors.

#### Scenario: An empty corpus
- **WHEN** the act meets a corpus without behaviors
- **THEN** the report says `verdict: refused — the corpus is empty`
- **AND** no verdict is recorded

### Requirement: Nine gates stand in one order
The machine SHALL judge the act against nine gates, in this order: a red build; a tree moved under answer, execute or describe intents; an unnamed drift; behaviors without a green pinned row; a row red or stale; unresolved lines; uncovered requirements; uncovered lines of the tree; an order awaiting the human.

#### Scenario: One order everywhere
- **WHEN** the act meets several shut gates
- **THEN** the report lists every one of them, a line each, in the gates' order
- **AND** the instruction speaks only the first

### Requirement: Every shut gate speaks its own words
The machine SHALL give every shut gate one note for the report, beginning `verdict: not yet —`, and one instruction that names the file to touch.

#### Scenario: A red build
- **WHEN** the build ended red
- **THEN** the note is `verdict: not yet — the build is red`

#### Scenario: A moved tree
- **WHEN** the tree moved under a locked submission and has not returned
- **THEN** the note is `verdict: not yet — the tree changed under answer/execute/describe intents (law:demand)`

#### Scenario: Nothing pinned green
- **WHEN** behaviors stand without a green pinned row
- **THEN** the note is `verdict: not yet — behaviors without a green pinned row: <behaviors>`

#### Scenario: A row behind
- **WHEN** a row is red or stale
- **THEN** the note is `verdict: not yet — a row is red or stale`

#### Scenario: Lines without a carrier
- **WHEN** lines of the stream are unresolved
- **THEN** the note is `verdict: not yet — unresolved lines: <lines with their reasons>`

#### Scenario: Requirements without a behavior
- **WHEN** requirements stand that no behavior with claims covers
- **THEN** the note is `verdict: not yet — the requirements <ids> stand uncovered by any behavior's covers`

#### Scenario: Holes in the tree
- **WHEN** lines of the universe are uncovered
- **THEN** the note is `verdict: not yet — uncovered lines: <the files spelled>`

#### Scenario: A question before the human
- **WHEN** an order stands awaiting
- **THEN** the note is `verdict: not yet — awaiting order <line>: <question>`

### Requirement: An open gate list records the verdict
The machine SHALL, with all nine gates open, append one `verdict` record and one `completion` record beside it.

#### Scenario: The report's line
- **WHEN** a verdict is recorded
- **THEN** the report says `verdict: #<n> on v<version>, run <run> recorded — signature <twelve hex digits>`

#### Scenario: The completion counted apart
- **WHEN** the act closes a verdict
- **THEN** the completed count on the state page rises by one, apart from the accepted and the refused

### Requirement: Every act that passes records a verdict of its own
The machine SHALL record a new verdict, with the next number, for every completion act that meets an open gate list — an act read a second time is no exception.

#### Scenario: The act submitted twice
- **WHEN** `done: true` is submitted after a verdict already stands and nothing moved
- **THEN** a second verdict is recorded, numbered two, with the same signature
- **AND** the history shows both

### Requirement: The verdict carries what it certified
The machine SHALL record in every verdict its number, the corpus version, the signature, the registry digest, one scope a behavior — its id and the claims digest it stood on — and the run that closed it.

#### Scenario: The record's fields
- **WHEN** a verdict is recorded
- **THEN** its record carries `n`, `corpus-version`, `signature`, `registry-digest`, `scopes` and `run`

### Requirement: The signature seals the corpus and the tree
The machine SHALL compute the signature as the SHA-256 of the corpus's canonical bytes followed, for each behavior in corpus order, by a NUL byte, the behavior's id, a NUL byte and its claims digest.

#### Scenario: The same corpus, the same tree
- **WHEN** nothing in the corpus and nothing in a claimed line changed between two verdicts
- **THEN** the two signatures are equal

#### Scenario: A claimed line moved
- **WHEN** a claimed line changes after a verdict
- **THEN** no recomputation gives the recorded signature again

### Requirement: The registry digest seals the words' account
The machine SHALL compute the registry digest as the SHA-256 of the canonical bytes of the standing requirements, markers, exclusions and open orders together.

#### Scenario: A requirement restated
- **WHEN** a requirement's prose changes
- **THEN** the next verdict carries a different registry digest

### Requirement: Verdicts are append-only
The machine SHALL never rewrite or remove a recorded verdict; the standing verdict is the last one recorded.

#### Scenario: A second finish
- **WHEN** a later verdict is recorded
- **THEN** the earlier record stands in the journal as it was

### Requirement: The standing line weighs the agent's judgments
The machine SHALL, on the line that announces a standing verdict, count the words marked not-a-requirement against the stream's size and the share of the tree the exclusions hold.

#### Scenario: The line
- **WHEN** a verdict stands on the current corpus version
- **THEN** the instruction reads `verdict #<n> standing — <marked> of <lines> words marked not-a-requirement, <p> % of the tree excluded — show <state.md> to the human; new work goes to <inbox.yaml> as a document`
