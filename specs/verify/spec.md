# The Verify Specification

## Purpose

The zone is within the agent's reach, and the ordinary call checks
only that the journal agrees with itself. The verify call is the
human's answer to that: the same machine, asked to prove the standing
corpus again from nothing — the build and every row run anew, the
journal's green facts count for nothing, and not one byte of the zone
is written. Its answer is the exit code. Run where the agent cannot
write — in a continuous integration job, on another machine, in a
hook — it makes a forged verdict fail exactly as an honest red one
does.

## Requirements

### Requirement: The verify call is spelled alone
The machine SHALL answer `punchtape --verify`, the flag alone on the line, as the verify call.

#### Scenario: Anything beside the flag
- **WHEN** `--verify` is launched with another argument
- **THEN** the machine answers the argument refusal

### Requirement: A zone must stand
The machine SHALL answer a verify call with no zone at or above the directory with `punchtape: no zone here — nothing to verify` and exit 1.

#### Scenario: Outside any zone
- **WHEN** the call runs where no `.punchtape` stands above
- **THEN** the machine says so and exits 1

### Requirement: An instance must stand
The machine SHALL answer a verify call over a zone without a journal with `punchtape: no instance here yet — nothing to verify` and exit 1, before taking the lock.

#### Scenario: An unborn zone
- **WHEN** the zone carries no journal
- **THEN** the machine says so and exits 1
- **AND** the lock file is the one thing the check may leave

### Requirement: The verify call writes nothing
The machine SHALL take the zone's lock like a run and SHALL write no record and no page, and SHALL never read the submission slot.

#### Scenario: A waiting submission
- **WHEN** `inbox.yaml` stands in the zone
- **THEN** the verify call leaves it untouched and judges the standing corpus alone

#### Scenario: After the call
- **WHEN** the verify call ends
- **THEN** the journal and every page of the zone carry the bytes they carried before

### Requirement: The chain is checked as in every run
The machine SHALL recompute the stream's chain first and SHALL answer damage as a run does.

#### Scenario: A damaged stream
- **WHEN** the stream's past does not recompose
- **THEN** the machine prints `punchtape: zone damaged: the demand stream's past changed` and exits 1

### Requirement: Everything runs again
The machine SHALL run the build and then every row of the standing corpus, the journal's green facts not counting.

#### Scenario: A red build
- **WHEN** the build ends red
- **THEN** no row runs and the call is not proven

#### Scenario: A row that was green
- **WHEN** a row stands green in the journal
- **THEN** it runs again, and only what it does now is judged

### Requirement: The verdict's gates judge the re-proof
The machine SHALL judge the freshly measured facts by the verdict's own gates, the drift included, in memory alone.

#### Scenario: A forged journal
- **WHEN** a journal claims greens its rows cannot reproduce
- **THEN** the call answers not proven

### Requirement: The terminal carries the whole answer
The machine SHALL print to the terminal a line a red row, a line a shut gate's note, the warnings, and the last line's verdict.

#### Scenario: A red row
- **WHEN** a row ran red
- **THEN** the terminal shows `red <row key> — <its broken facts, joined by a semicolon>`

#### Scenario: An empty corpus
- **WHEN** the corpus carries no behavior
- **THEN** the terminal shows `verdict: not yet — the corpus is empty`

### Requirement: The last line answers in two spellings
The machine SHALL end with `punchtape: verify — proven — <n> rows run green — <the judgments>` and exit 0 only when behaviors stand, no gate is shut and no warning was raised, and with `punchtape: verify — not proven — <the judgments>` and exit 1 otherwise.

#### Scenario: Proven
- **WHEN** the build is green or absent, every row ran green and every gate is open
- **THEN** the last line names how many rows ran green and the exit code is 0

#### Scenario: Not proven
- **WHEN** anything fell short
- **THEN** the last line says so and the exit code is 1

#### Scenario: A budget spent
- **WHEN** the run's budget could not fit every row
- **THEN** the warning is printed and the call is not proven

### Requirement: The scratch clears after the call
The machine SHALL remove the zone's `tmp` directory after the verify call, as after a run.

#### Scenario: Files a row left
- **WHEN** a re-run row wrote scratch files
- **THEN** they are gone when the call ends

#### Scenario: A scratch that will not clear
- **WHEN** `tmp` cannot be removed
- **THEN** the machine prints `punchtape: tmp clear: <error>` and exits 1
