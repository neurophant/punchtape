# The Call Specification

## Purpose

The call is the machine's whole surface: one binary, launched with no
arguments, anywhere at or above the working root. This capability is
everything that happens from the launch to the moment an instance
stands open: which arguments the binary answers, how it finds the
zone, how callers take turns, what it says when there is no zone and
when there is no instance yet, and how a zone is born. What happens
next — one pass of the machine — belongs to `run`; the human's own
re-proof belongs to `verify`.

## Requirements

### Requirement: The call takes no arguments
The machine SHALL treat a launch with no arguments as the call, and SHALL answer exactly two other spellings, each alone on the line: `--version` and `--verify`.

#### Scenario: The plain call
- **WHEN** the binary is launched with no arguments
- **THEN** the call runs from the directory it was launched in

#### Scenario: The version spelling
- **WHEN** the binary is launched with `--version` and nothing else
- **THEN** the machine answers the version call

#### Scenario: The verify spelling
- **WHEN** the binary is launched with `--verify` and nothing else
- **THEN** the machine answers the verify call, described in `verify`

#### Scenario: Any other line is refused
- **WHEN** the launch carries any other arguments — an unknown flag, a bare word, or several arguments
- **THEN** the machine prints exactly one line: ``punchtape: the call takes no arguments — run `punchtape` alone; this refusal is the whole action of this launch``
- **AND** exits with code 1
- **AND** touches no state at all

### Requirement: The version answers before any state
The machine SHALL print `punchtape <version>` and exit 0 for the version spelling, before it looks for a zone or takes any lock.

#### Scenario: Version far from any zone
- **WHEN** `punchtape --version` runs in a directory with no zone at or above it
- **THEN** the terminal receives exactly `punchtape 0.7.0` and one newline
- **AND** the exit code is 0
- **AND** nothing is created

#### Scenario: The version beside a forbidden argument
- **WHEN** `punchtape` is launched with `--version --verify`
- **THEN** the machine answers the argument refusal, not the version

### Requirement: The working root is the nearest zone carrier
The machine SHALL resolve the working root as the nearest directory at or above the starting directory that carries an entry named `.punchtape`.

#### Scenario: The call from the root
- **WHEN** the starting directory carries `.punchtape`
- **THEN** that directory is the working root

#### Scenario: The call from deep inside the tree
- **WHEN** the starting directory has no `.punchtape` but an ancestor does
- **THEN** the nearest such ancestor is the working root
- **AND** the call behaves exactly as it would from that root

#### Scenario: No zone anywhere above
- **WHEN** no directory from the starting one up to the filesystem root carries `.punchtape`
- **THEN** the launch is a first contact

### Requirement: First contact prints the contract
The machine SHALL answer a launch with no zone at or above it by printing the whole contract to the terminal and exiting 0, creating nothing.

#### Scenario: A bare directory
- **WHEN** `punchtape` runs in a directory that never saw the machine
- **THEN** the terminal receives exactly the bytes of the English contract — the same bytes a born zone carries in `contract.md`
- **AND** the exit code is 0
- **AND** no file or directory appears anywhere

### Requirement: One run at a time behind the zone's lock
The machine SHALL take an exclusive lock on the zone's lock file before it touches anything else in the zone, and SHALL hold it until the launch ends.

#### Scenario: A parallel caller waits its turn
- **WHEN** a second launch finds the lock held by a running one
- **THEN** the error stream receives `punchtape: another run holds the zone's lock — waiting for it to end`
- **AND** the second waits until the lock is free
- **AND** then proceeds over the state the first left behind

#### Scenario: The lock outlives no holder
- **WHEN** the holder dies mid-run
- **THEN** the kernel frees the lock
- **AND** the next launch takes it without any repair

#### Scenario: The lock cannot be taken
- **WHEN** the lock file cannot be opened
- **THEN** the machine prints `punchtape: zone lock: <error>` and exits 1

#### Scenario: The lock cannot be released
- **WHEN** the call ended and the lock's release fails
- **THEN** the machine prints `punchtape: zone lock release: <error>` after its own last line
- **AND** the exit code stays the call's

### Requirement: An unborn zone answers in two parts
The machine SHALL print the whole contract, and then, while the stream carries no non-empty line, one instruction — and SHALL create nothing but the lock file.

#### Scenario: A zone directory without a journal and without words
- **WHEN** the zone carries no `journal` directory and its `demands.md` is missing or holds no non-empty line
- **THEN** the machine prints the contract
- **AND** then prints `punchtape: no instance yet — put the human's words verbatim into <demands.md> and run again`, where the path is spelled from the caller's directory
- **AND** exits with code 0
- **AND** leaves only the lock file in the zone

#### Scenario: Whatever else the zone directory carries
- **WHEN** the zone directory stands without a journal, whatever other files it holds
- **THEN** the machine answers exactly as for an empty zone — no journal is the first contact

### Requirement: The first non-empty line births the zone
The machine SHALL birth the instance on the run that first finds a non-empty line in the stream and no journal.

#### Scenario: The birth record
- **WHEN** the birth runs
- **THEN** the journal directory is created
- **AND** a `birth` record lands first, carrying the creating machine's version
- **AND** a `demand-append` record lands second, covering all the stream's initial lines with the chain's genesis link

#### Scenario: The zone's first files
- **WHEN** the birth runs
- **THEN** the zone gains the teaching pages `contract.md`, `template.yaml` and `reference.md`
- **AND** an empty corpus image, a state page, a report page, a knowledge page and the spec index
- **AND** the stream file itself survives untouched

#### Scenario: The birth run continues
- **WHEN** the birth has landed
- **THEN** the same launch continues as an ordinary run over the newborn instance
- **AND** the terminal shows the contract followed by the run's one line

### Requirement: The birth is atomic among parallel runs
The machine SHALL let exactly one launch win the birth: the creation of the journal directory is the birth itself.

#### Scenario: Two launches race
- **WHEN** a launch finds the journal directory already created by another and carrying its birth record
- **THEN** it writes no second birth record
- **AND** it continues as an ordinary pass over the living instance

#### Scenario: The race left no record
- **WHEN** a launch finds the journal directory already created and carrying no record
- **THEN** it writes no birth record of its own
- **AND** it refuses by name, as the requirement on a journal without a birth record says

### Requirement: A birth that cannot land fails loudly
The machine SHALL answer a failed birth with one error line and exit 1, never a half-born instance.

#### Scenario: The stream cannot be read
- **WHEN** `demands.md` exists and cannot be read
- **THEN** the machine prints `punchtape: birth failed: <error>` and exits 1

#### Scenario: A zone file cannot be written
- **WHEN** one of the birth's writes fails
- **THEN** the machine prints `punchtape: birth write <file>: <error>` and exits 1

### Requirement: A zone born by another machine is refused
The machine SHALL refuse a zone whose birth record names another machine version, before any other record folds.

#### Scenario: A foreign birth
- **WHEN** the journal's first record carries a birth version different from this machine's
- **THEN** the machine prints `punchtape: zone born by machine <born version> — this machine is <version>; archive it (cp -r .punchtape .punchtape-archive) and start fresh`
- **AND** exits with code 1
- **AND** writes nothing

### Requirement: Instructions name files from the caller
The machine SHALL spell every zone file it names in an instruction as a path relative to the caller's working directory whenever that spelling exists, and as the absolute path otherwise.

#### Scenario: The caller at the root
- **WHEN** the call runs from the working root
- **THEN** the instruction names `.punchtape/state.md`

#### Scenario: The caller two levels down
- **WHEN** the call runs from a directory two levels below the working root
- **THEN** the instruction names `../../.punchtape/state.md`

### Requirement: The exit code answers in two values
The machine SHALL exit 0 when the machine worked — red rows are data, not an error — and 1 when the call did not happen.

#### Scenario: Red rows are not a failure of the call
- **WHEN** a run measures red rows and completes
- **THEN** the exit code is 0

#### Scenario: The call did not happen
- **WHEN** the zone is damaged, the journal cannot load, a machine-owned write cannot land, a pin or a universe line is malformed, the zone is foreign, or the launch carried arguments
- **THEN** the exit code is 1

### Requirement: A journal without a birth record is refused
The machine SHALL refuse a journal that carries no birth record first, before any record folds, SHALL write nothing, and SHALL answer a journal of one epoch file that never landed its birth record — no record in the file, or the first one cut mid-line — with the recipe to birth the zone anew.

#### Scenario: A hand-made journal directory
- **WHEN** the journal directory exists but holds no epoch file
- **THEN** the machine prints `punchtape: the journal directory <path> is empty — an instance is born by a record, never by a directory; remove the empty directory and run again`, the path spelled from the caller's directory
- **AND** exits with code 1
- **AND** leaves the directory as it found it and writes no page

#### Scenario: One epoch file and no record
- **WHEN** the journal holds one epoch file and the file carries no record
- **THEN** the machine prints `punchtape: the journal carries one epoch file and no record — an instance is born by a record, never by a file; remove the journal directory <path> and run again to birth it anew`, the path spelled from the caller's directory
- **AND** exits with code 1
- **AND** leaves the directory as it found it and writes no page
- **AND** the launch after the directory is removed births the zone

#### Scenario: A birth record cut mid-write
- **WHEN** the journal holds one epoch file and its first record does not end with a newline
- **THEN** the machine prints `punchtape: the birth record is cut mid-write — the zone was not born and nothing stands in it; remove the journal directory <path> and run again to birth it anew`, the path spelled from the caller's directory
- **AND** exits with code 1
- **AND** leaves the file as it found it — no quarantine, no repair — and writes no page
- **AND** the launch after the directory is removed births the zone

#### Scenario: Records without a birth
- **WHEN** the journal carries records and its first is not a birth record
- **THEN** the machine prints `punchtape: the journal carries records but no birth record first — it was not born by a machine; archive it (cp -r .punchtape .punchtape-archive) and start fresh`
- **AND** exits with code 1
- **AND** writes nothing
