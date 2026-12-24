# The Run Specification

## Purpose

One pass of the machine is the run: everything that happens between
an open instance and the terminal's one line. The behavior is a pure
function of the zone's content — the same zone gives the same run,
every time. This capability is the run as a whole: its steps in their
fixed order, the number it records under, the record it leaves when
facts changed, the lessons it fixes as data, the render of the zone's
pages, and the line it speaks at the end.

## Requirements

### Requirement: A run is one fixed sequence
The machine SHALL pass through one run in this order: the chain check, the submission slot, the executions, the build, the measurement of the claims, the execution of the stale rows, the tree-lock comparison, the run record, the verdict step, the report, the render of the pages, and the finish.

#### Scenario: The same zone, the same run
- **WHEN** the machine is launched twice over a zone nothing touched in between
- **THEN** the second pass answers exactly as the first
- **AND** changes nothing

### Requirement: The chain check comes first
The machine SHALL recompute the stream's chain before any other step, and SHALL end the run at once when the past does not recompose.

#### Scenario: A damaged stream
- **WHEN** the chain does not recompose
- **THEN** the machine prints `punchtape: zone damaged: the demand stream's past changed`
- **AND** exits with code 1
- **AND** no other step runs

### Requirement: A journal write that fails stops the run
The machine SHALL answer a record it cannot append with one error line and exit 1.

#### Scenario: A full disk
- **WHEN** the journal cannot take a record
- **THEN** the machine prints `punchtape: <error>` and exits 1

### Requirement: A fact-changing run takes a number
The machine SHALL count a run in the run number only when it changed facts — a build ran, a row executed, an execution landed — and SHALL journal one `run` record for it.

#### Scenario: A run that only measured
- **WHEN** a run found no submission, ran no build, executed nothing and closed no verdict
- **THEN** no record lands and the run number stands

#### Scenario: A run that executed a row
- **WHEN** a run executed one stale row
- **THEN** the run number rises by one
- **AND** the record carries the number, the build's fact when one ran, the executed rows' facts and the lessons

### Requirement: The dated pages name the last fact-changing run
The machine SHALL head `report.md`, `state.md` and the spec index with the number of the last run that changed facts; the trace and the knowledge pages SHALL carry no run number — they change only when their content does.

#### Scenario: One number everywhere
- **WHEN** the report, the state and the spec index render
- **THEN** their headers all name the same run number

#### Scenario: The windowed pages
- **WHEN** the trace and the knowledge pages render
- **THEN** their heads name the page alone, and a run that moved only its number leaves the files as they stand

### Requirement: A lesson is a fixed red, kept as data
The machine SHALL journal, as a lesson, a row that turned from red to green in one run while its own bytes changed: the first broken fact of the red as its reason, the broken facts, the row's bytes before and after, and the two run numbers.

#### Scenario: An expectation corrected
- **WHEN** a row stood red at the run before, its expectation was corrected, and it ran green
- **THEN** the run record carries a lesson with the red's facts, both versions of the row and both run numbers

#### Scenario: A row that stood while the code was fixed
- **WHEN** a row turned green and its bytes are the ones that stood red
- **THEN** no lesson is recorded — nothing of the row was learned

#### Scenario: No model in the loop
- **WHEN** a lesson is written
- **THEN** the machine measured it itself, with no token of any model spent

### Requirement: Pages are written whole and only when they change
The machine SHALL rewrite each generated page of the zone in one action when its content differs from the file's bytes, and SHALL touch nothing when it does not.

#### Scenario: An unchanged page
- **WHEN** a page's composed bytes equal the file's
- **THEN** the file is not written

### Requirement: A page that cannot land fails the run
The machine SHALL answer a generated page or a machine-owned file it cannot write with one error line naming it, and exit 1.

#### Scenario: A state page that will not land
- **WHEN** `state.md` cannot be written
- **THEN** the machine prints `punchtape: state view: <error>` and exits 1

#### Scenario: The others
- **WHEN** the report, the trace — its window or its ledger —, the knowledge page — the same —, the exclusions proposal, the spec pages, the corpus image, the tree cache or a teaching page cannot be written
- **THEN** the machine names it the same way — `report view`, `trace view`, `knowledge view`, `proposal view`, `spec view`, `corpus view`, `tree cache`, `contract view`, `template view`, `reference view`

### Requirement: The finish restores the zone
The machine SHALL end every run with the same last steps: heal the corpus image, write the walk cache when the walk moved it, ensure the `AGENTS.md` block, refresh the teaching pages, and clear the scratch.

#### Scenario: The corpus image
- **WHEN** the canonical bytes of the standing corpus differ from `corpus.yaml`
- **THEN** the file is rewritten to the canonical bytes

### Requirement: The terminal receives one line
The machine SHALL end a run that worked with exactly one terminal line on the standard output: `punchtape: run <N> — <instruction>`; what the machine says while it works goes to the error stream.

#### Scenario: The pointer
- **WHEN** a run ends
- **THEN** the terminal carries the run's number and the next action with the file to touch
- **AND** nothing else — every other answer is a file of the zone

### Requirement: The terminal and the state speak one instruction
The machine SHALL compute the run's instruction once and SHALL print it both in the terminal line and as the state page's `next:` line.

#### Scenario: Never two truths
- **WHEN** a run ends
- **THEN** the text after the dash is byte for byte the text after `next:` on the state page
