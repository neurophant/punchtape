# The Drift Specification

## Purpose

A verdict certifies a tree. The tree keeps moving. Drift is the
machine's honest word for a certified behavior whose claimed lines no
longer match what the verdict recorded — nothing watches anything; it
is arithmetic over journaled facts and fresh digests. This capability
is how drift is seen, which run is named as its witness, how it is
named by later work and healed, and the chronicle the state page
keeps of verdicts, drifts and heals.

## Requirements

### Requirement: Drift is a moved claim under a verdict
The machine SHALL see drift when a behavior the standing verdict certified carries a claims digest different from the one the verdict recorded for it.

#### Scenario: A certified line changes
- **WHEN** a line claimed by a certified behavior changes after the verdict
- **THEN** the verdict stands open, in drift

#### Scenario: An uncertified behavior changes
- **WHEN** a behavior added after the verdict has its lines changed
- **THEN** no drift is seen — the verdict certified nothing of it

### Requirement: A run is named as the witness
The machine SHALL name as the drift's witness the first run past the verdict that executed a row of a drifted behavior against claims other than the verdict's recorded ones, and the current run when no such run stands.

#### Scenario: An edit executed
- **WHEN** a run past the verdict re-ran a drifted behavior's rows after its lines had moved
- **THEN** that run is the witness
- **AND** the state's verdict line reads `… — open (drift since run <witness>)`

#### Scenario: An edit not yet executed
- **WHEN** the lines moved but no run has executed the drifted behavior's rows since
- **THEN** the current run is named

### Requirement: Unnamed drift holds a new verdict
The machine SHALL block a new verdict until a submission lands after the witness run.

#### Scenario: Drift unnamed
- **WHEN** the act meets a drift no submission has followed
- **THEN** the report says `verdict: not yet — drift unresolved: a submission must come after run <witness>`
- **AND** the instruction reads `verdict drifted since run <witness> — re-earn it: submit after that run, then write done: true to <inbox.yaml> and run`

#### Scenario: Drift named
- **WHEN** a submission was accepted after the witness run
- **THEN** the drift no longer blocks

### Requirement: Red rows under a verdict are drift
The machine SHALL enter the history as a drift every run after a recorded verdict that measured red rows.

#### Scenario: The history line
- **WHEN** a run under a standing verdict ends with red rows
- **THEN** the history reads `run <n>: <count> rows RED — drift: <the rows' keys>`

### Requirement: A heal is the first clean run after a drift
The machine SHALL enter the history as healed the first run after a drift that measured no red row.

#### Scenario: The heal
- **WHEN** a run with no red row follows a drift
- **THEN** the history reads `run <n>: healed`

#### Scenario: A closing report names the heal
- **WHEN** a verdict is recorded in the run that healed a drift
- **THEN** the report carries `drift healed: run <witness> caught, run <n> green again`

### Requirement: The history is read from the journal
The machine SHALL build the verdict history from the journal's records alone — every recorded verdict, every drift, every heal — and SHALL invent nothing the journal does not carry.

#### Scenario: A verdict in the history
- **WHEN** a verdict was recorded
- **THEN** the history reads `run <run>: verdict #<n> on v<version> recorded — <twelve hex digits>`

#### Scenario: The last ten
- **WHEN** more than ten events stand
- **THEN** the state page shows the recent ten and counts the rest — `- … and <n> more — see .punchtape/journal`

### Requirement: The verdict line speaks one standing
The machine SHALL end the state's verdict line with exactly one of three: ` — open (drift since run <witness>)`, ` — standing over <n> uncovered lines`, or ` — standing`.

#### Scenario: The precedence
- **WHEN** both a drift and uncovered lines stand
- **THEN** the line speaks the drift
