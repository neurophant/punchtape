# The Report Specification

## Purpose

`report.md` is the last fact-changing event's whole picture: what the
run's commands did and why each red row is red. The agent reads it to
know what to fix; the human reads it to see expected against actual.
It is rewritten whole whenever it moves, so no old word outlives its
run, and it is the one page a refusal speaks through line by line.

## Requirements

### Requirement: The report is headed by the run
The machine SHALL head `report.md` with `# punchtape report — run <N>`.

#### Scenario: The header
- **WHEN** the report is written
- **THEN** its first line names the run whose facts it carries

### Requirement: The report moves only when something moved
The machine SHALL rewrite the report only for a run that changed facts, carried a warning, or spoke the verdict's notes.

#### Scenario: A run that changed nothing
- **WHEN** a run measured and rendered only
- **THEN** the previous report stands as it was

#### Scenario: Before any run
- **WHEN** the zone is newborn
- **THEN** the report reads `# punchtape report` and `no run yet`

### Requirement: The build's outcome is one line
The machine SHALL write the build's fact first when a build ran.

#### Scenario: The four spellings
- **WHEN** the build ran
- **THEN** the line is `build: RED — <reason>`, `build: RED — timed out after <duration>`, `build: RED — exit <code>` or `build: exit 0`

### Requirement: Executions are listed with their output
The machine SHALL list each execution of the run under `executions:` as `- <lines> — <command> — exit <code>` and its output on the line below.

#### Scenario: A short output
- **WHEN** the execution's output was stored in the record
- **THEN** the line below reads `  stdout: <the output>`

#### Scenario: A long output
- **WHEN** the output went to the object store
- **THEN** the line below reads `  stdout: <the address>`

### Requirement: Green is counted, red is explained
The machine SHALL write `green: <n>` for the rows that held, and SHALL group every red row under its broken facts, one block a reason, the reason first seen first.

#### Scenario: One reason, three rows
- **WHEN** three rows broke on the same fact
- **THEN** the fact stands once and the three rows' keys are listed under it

#### Scenario: Nothing to explain
- **WHEN** no row executed and no note stands
- **THEN** the report reads `no stale rows`

### Requirement: The verdict's outcome is spoken among the facts
The machine SHALL write the verdict's notes — every shut gate's note, or the recorded verdict's line — in the report of the run that carried the act.

#### Scenario: Not yet
- **WHEN** the act met shut gates
- **THEN** each gate's note stands as its own paragraph

#### Scenario: Recorded
- **WHEN** the verdict was recorded
- **THEN** the report carries `verdict: #<n> on v<version>, run <run> recorded — signature <twelve hex digits>`

### Requirement: Warnings are spoken
The machine SHALL write the run's warnings among the notes.

#### Scenario: The budget
- **WHEN** the run's budget ran out
- **THEN** the report carries `run budget spent — <n> rows wait the next run`

### Requirement: A refusal turns the report into its list
The machine SHALL write a refused run's report as one line per refusal — `<field>: <fact> (<law>)` — and one pointer at the end.

#### Scenario: The refused report
- **WHEN** a submission is refused
- **THEN** the report holds the refusals and ends `the submission stays in <inbox.yaml> — fix it there and run again`

### Requirement: Blocks are separated by one empty line
The machine SHALL place exactly one empty line before each block that follows another, never two.

#### Scenario: No stacked emptiness
- **WHEN** two blocks follow each other
- **THEN** one empty line stands between them
