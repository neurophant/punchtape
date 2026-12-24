# The Order of Execution Specification

## Purpose

One run of the machine executes three kinds of commands in a fixed
order: the executions an accepted submission asked for, the build the
corpus declares, and the rows whose proofs are stale. This capability
is that order and its laws — a red build that freezes every row while
the submission still lands, executions whose facts ride the journal,
rows one at a time in the corpus's order, and the run's own budget
that lets what does not fit wait for the next run.

## Requirements

### Requirement: A run executes in one order
The machine SHALL execute, in this order: the executions of an accepted submission, then the build, then the stale rows.

#### Scenario: All three in one run
- **WHEN** a run accepts a submission carrying an `execute` intent, the corpus declares a build and rows stand stale
- **THEN** the execution runs first, the build second, the rows last

### Requirement: The build runs first on every launch
The machine SHALL run the corpus's declared build on every launch, ahead of every row, under the same command law as a row.

#### Scenario: A quiet launch
- **WHEN** the machine is launched with no submission and a build stands in the corpus
- **THEN** the build runs before the rows are considered

#### Scenario: No build declared
- **WHEN** the corpus carries no build
- **THEN** nothing runs ahead of the rows

### Requirement: A red build freezes the rows
The machine SHALL execute no row in a run whose build ended red — a non-zero exit, a deadline passed or a launch failure.

#### Scenario: The freeze
- **WHEN** the build exits non-zero
- **THEN** no row executes that run
- **AND** the run's record carries the build's fact alone

#### Scenario: The next instruction
- **WHEN** the build stands red
- **THEN** the instruction reads `build red — read <report.md>, fix the build, run again`

### Requirement: The submission still lands under a red build
The machine SHALL accept or refuse a submission exactly as it would with a green build, a red build notwithstanding.

#### Scenario: A document beside a broken build
- **WHEN** a run carries a valid submission and the build ends red
- **THEN** the corpus moves by the submission
- **AND** the rows wait for a run with a green build

### Requirement: The build's fact is spoken plainly
The machine SHALL print the build's outcome on the report as one line.

#### Scenario: A build that did not start
- **WHEN** the build's command failed to launch
- **THEN** the report says `build: RED — <error>`

#### Scenario: A build that hung
- **WHEN** the build met its deadline
- **THEN** the report says `build: RED — timed out after <duration>`

#### Scenario: A build that failed
- **WHEN** the build exited non-zero
- **THEN** the report says `build: RED — exit <code>`

#### Scenario: A build that passed
- **WHEN** the build exited zero
- **THEN** the report says `build: exit 0`

### Requirement: Executions run for the machine's own sake
The machine SHALL run, once per accepted submission and in the intents' order, the command of every `execute` intent, and SHALL journal each as one `execution-fact` record.

#### Scenario: The fact's content
- **WHEN** an execution ran
- **THEN** its record carries the run's number, the lines the intent declared, the command, the exit code and the digest of the output

#### Scenario: An execution that could not start
- **WHEN** the command failed to launch
- **THEN** the fact carries the exit code −1

#### Scenario: An execution every time
- **WHEN** the same document were submitted again in a new submission
- **THEN** its executions run again — an execution stands on no proof

### Requirement: An execution's output is journaled to a bound
The machine SHALL store an execution's standard output in the record when it is at most 4096 bytes and is UTF-8 text, and in the object store otherwise, the record carrying the digest and the address.

#### Scenario: A short output
- **WHEN** the execution printed under 4096 bytes of text
- **THEN** the record carries the bytes themselves

#### Scenario: A long output
- **WHEN** the execution printed more
- **THEN** the record carries the object's address instead of the bytes

#### Scenario: An output that is not text
- **WHEN** the execution printed bytes that are not UTF-8, however few
- **THEN** the record carries the object's address and the digest of the raw bytes, and no inline output
- **AND** the next launch opens the zone over the record

### Requirement: Rows run one at a time in corpus order
The machine SHALL execute the stale rows strictly one after another, the behaviors in the corpus's order and each behavior's rows in their places.

#### Scenario: Never two at once
- **WHEN** many rows stand stale
- **THEN** each starts only after the previous one ended and its group is gone

### Requirement: The run has a budget
The machine SHALL spend at most the run's budget — 3600 seconds unless the zone pins another — on its rows and executions, and SHALL let what does not fit wait for the next run.

#### Scenario: The budget spent
- **WHEN** the time already spent plus the next row's deadline would overrun the budget
- **THEN** the row does not start
- **AND** the report carries the warning `run budget spent — <n> rows wait the next run`

#### Scenario: What counts
- **WHEN** the build ran for an hour
- **THEN** the budget is untouched — only rows and executions spend it
