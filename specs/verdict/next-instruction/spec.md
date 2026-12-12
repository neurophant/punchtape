# The Next Instruction Specification

## Purpose

Every run ends with one sentence: what to do now. The machine has one
instruction for every state it can stand in — never two truths, never
a guess — and the same sentence is the terminal's line and the state
page's `next:` line. This capability is the order in which the
machine decides which instruction speaks.

## Requirements

### Requirement: One state, one instruction
The machine SHALL answer every state it can stand in with exactly one instruction, computed from the standing alone.

#### Scenario: Never two truths
- **WHEN** a run ends
- **THEN** the terminal and the state page carry the same instruction

### Requirement: A red build speaks first
The machine SHALL answer a run whose build ended red with `build red — read <report.md>, fix the build, run again`, whatever else stands.

#### Scenario: A broken build beside red rows
- **WHEN** the build is red and rows are stale
- **THEN** the instruction names the build alone

### Requirement: An empty corpus asks for the first document
The machine SHALL answer a corpus without behaviors, requirements, markers, exclusions, orders and build with `corpus empty — submit the first document as <inbox.yaml> (copy <template.yaml>)`.

#### Scenario: A newborn zone
- **WHEN** the zone was just born
- **THEN** the instruction asks for the first document

### Requirement: A corpus without behaviors asks for one
The machine SHALL answer a corpus that carries registry parts or a build but no behavior with `no behaviors stand — submit to <inbox.yaml> a behavior with a pinned row`.

#### Scenario: Requirements and nothing to prove them
- **WHEN** requirements stand and no behavior does
- **THEN** the instruction asks for a behavior with a pinned row

### Requirement: The first shut verdict gate speaks
The machine SHALL answer, with no red build and behaviors standing, the instruction of the first shut verdict gate.

#### Scenario: A moved tree
- **WHEN** the tree moved under a locked submission and has not returned
- **THEN** the instruction reads `the tree moved under answer/execute/describe intents (law:demand) — fix the bytes back or submit the change as work to <inbox.yaml>`

#### Scenario: A drift still unnamed
- **WHEN** a verdict stands and the tree moved after the run that witnessed it, and no submission came since
- **THEN** the instruction reads `verdict drifted since run <witness> — re-earn it: submit after that run, then write done: true to <inbox.yaml> and run`

#### Scenario: Behaviors without a green pin
- **WHEN** a behavior stands without a row that is both pinned and green
- **THEN** the instruction reads `behaviors without a green pinned row: <behaviors> — submit to <inbox.yaml> a row whose expect pins its exact output`

#### Scenario: Rows behind
- **WHEN** rows stand red
- **THEN** the instruction reads `<n> row(s) red — read <report.md>, fix, run again`

#### Scenario: Rows stale and nothing red
- **WHEN** only stale rows hold the verdict
- **THEN** the instruction reads `<n> row(s) stale — run again to execute them`

#### Scenario: Unresolved lines
- **WHEN** lines of the stream hold the verdict
- **THEN** the instruction reads `unresolved lines: <lines> — submit to <inbox.yaml> the carrier each declared outcome asks (a requirement on the line, a not-a-requirement marker, or an answer — removing a carrier re-opens its line)`

#### Scenario: Requirements uncovered
- **WHEN** requirements stand uncovered
- **THEN** the instruction reads `the requirements <ids> stand uncovered — submit to <inbox.yaml> a behavior whose covers name them`

#### Scenario: Holes in the tree
- **WHEN** lines of the tree stand claimed by no behavior and excluded by no range
- **THEN** the instruction reads `<n> uncovered lines — submit their claims or loud exclusions to <inbox.yaml>`

#### Scenario: An order awaits the human
- **WHEN** an order stands in the state `awaiting`
- **THEN** the instruction reads `awaiting order <line>: <question> — put the human's answer into <demands.md> to close it`

#### Scenario: The act is next
- **WHEN** every gate is open and no verdict stands on the current corpus version
- **THEN** the instruction reads `all green — write done: true to <inbox.yaml> and run to record the verdict`

### Requirement: A standing verdict asks to be shown
The machine SHALL answer a verdict standing on the current corpus version, with every gate open, with the line that carries the machine's two judgments.

#### Scenario: The work is done
- **WHEN** a verdict stands and nothing moved since
- **THEN** the instruction reads `verdict #<n> standing — <marked> of <lines> words marked not-a-requirement, <p> % of the tree excluded — show <state.md> to the human; new work goes to <inbox.yaml> as a document`

#### Scenario: A verdict on an older version
- **WHEN** a verdict stands on a corpus version below the current one and every gate is open
- **THEN** the instruction asks for the act again — the new work is not certified

### Requirement: A refusal speaks its own instruction
The machine SHALL answer a refused submission with `submission refused — read <report.md>, fix inbox.yaml in place, run again`.

#### Scenario: The refused run
- **WHEN** a submission is refused
- **THEN** the run ends with that instruction, before any gate is asked

### Requirement: Every instruction names the file to touch
The machine SHALL spell in every instruction the zone file the next action touches, as a path from the caller's directory.

#### Scenario: The files an instruction names
- **WHEN** any instruction speaks
- **THEN** it names `inbox.yaml`, `report.md`, `state.md`, `template.yaml` or `demands.md`, alone or beside the others
