# The Journal Specification

## Purpose

The journal is the one source of truth: an append-only stream of
records under the zone's `journal` directory. Everything else the
zone shows is an image of it. A record carries no wall clock — order
is a record's place, identity is its bytes — so the journal of one
history is byte-identical on every machine. This capability is the
record kinds and their payloads, the codec that admits only what the
machine itself wrote, the fold that rebuilds the present from the
past, the epoch files the stream lives in, and what happens to a
write that was cut in the middle.

## Requirements

### Requirement: The journal is the one source of truth
The machine SHALL keep every fact of the instance as a record appended to the journal under `.punchtape/journal`, and SHALL derive every other file of the zone from it.

#### Scenario: Never edited by hand
- **WHEN** a record of the journal is altered by hand
- **THEN** the machine refuses it by name, and the run does not start

### Requirement: Records carry no wall clock
The machine SHALL write no time into any record: a record's order is its place in the stream and its identity is its bytes.

#### Scenario: The same history on two machines
- **WHEN** a zone is copied whole to another machine
- **THEN** its journal is byte-identical there

### Requirement: There are ten record kinds
The machine SHALL journal exactly ten kinds — `birth`, `submission`, `demand-append`, `no-new-demands`, `run`, `verdict`, `refusal`, `completion`, `execution-fact` and `tree-lock` — and SHALL let exactly one payload of the record's kind stand in a record.

#### Scenario: A record without its payload
- **WHEN** a record's kind names a payload that is absent
- **THEN** the record does not load: `record kind "<kind>" carries no payload of its kind`

#### Scenario: A record with a foreign payload
- **WHEN** a record holds a payload that is not its kind's own
- **THEN** the record does not load the same way

### Requirement: The codec admits only what the marshal wrote
The machine SHALL decode a record only when it is strict in its fields and marshals back byte for byte to the bytes it was read from.

#### Scenario: A hand-edited record
- **WHEN** a record's bytes differ from what the marshal produces for its content
- **THEN** the machine answers `record does not round-trip byte-exact`

#### Scenario: A record cut mid-line
- **WHEN** a record's bytes do not end with a newline
- **THEN** the machine answers `record cut mid-line`
- **AND** the answer is the codec's own named error, so a caller tells a write cut from damage by hand

### Requirement: A journal that cannot load stops the call
The machine SHALL answer a record that does not parse with one error line and exit 1, before any record folds.

#### Scenario: The damage line
- **WHEN** a record outside the final position of its epoch does not parse
- **THEN** the machine prints `punchtape: journal: record <n> of <file> does not parse: <reason>` and exits 1
- **AND** a first record cut mid-line in a journal of one epoch file is answered by the call's recipe to birth the zone anew instead

### Requirement: The stream lives in numbered epochs
The machine SHALL keep the records in files named `epoch-NNNNN.yaml`, five digits, read in number order, each record one YAML document behind a `---` line at a line's start.

#### Scenario: The first epoch
- **WHEN** a zone is born
- **THEN** the birth's records land in `epoch-00001.yaml`

#### Scenario: A separator only at a line's start
- **WHEN** a record's text holds three dashes inside a line or indented
- **THEN** it is content, not a separator

### Requirement: An accepted submission gets an epoch of its own
The machine SHALL rotate the stream before a submission's records land, so every accepted submission's records live in an epoch alone, and SHALL never stack empty epochs.

#### Scenario: The second submission
- **WHEN** the second submission is accepted
- **THEN** its records land in `epoch-00002.yaml`

#### Scenario: A fresh epoch standing
- **WHEN** the live epoch is still empty at a rotation
- **THEN** no new file is created

### Requirement: The fold rebuilds the present from the past
The machine SHALL rebuild the standing by replaying every record, oldest to newest: births fix the origin, submissions move the corpus and apply the carriers, runs set the row facts, verdicts stand, refusals and completions count.

#### Scenario: A pure replay
- **WHEN** the same records fold twice
- **THEN** the standing is the same both times

#### Scenario: An object the journal names is gone
- **WHEN** a submission record names an object the store does not carry
- **THEN** the fold fails and the call does not happen

#### Scenario: An object that does not decode
- **WHEN** an object a submission record names does not decode as a behavior
- **THEN** the fold fails naming the behavior, the object's address and the decode's own words, and the call does not happen

#### Scenario: A journal without a birth record first
- **WHEN** the journal carries no record, or carries records whose first is not a birth record
- **THEN** no record folds: the call is refused by name and does not happen

### Requirement: The present folds into one standing
The machine SHALL hold the fold's whole answer in one standing: the birth's version, the chain, the corpus version and the build, the registry, the behaviors and their order, the row facts, the run number, the verdict, the counts, the lessons, the line outcomes with their carriers, the tree-lock hold and the notes.

#### Scenario: One standing, every decision
- **WHEN** the machine decides anything in a run
- **THEN** it decides on the standing alone

### Requirement: A torn tail is quarantined, not trusted
The machine SHALL, when the last record of an epoch file does not parse, load the records before it, move the torn bytes to a sidecar named after the epoch with the suffix `.torn`, and rebuild the epoch file from its intact records.

#### Scenario: A crash mid-write
- **WHEN** the machine finds an epoch whose last record was cut
- **THEN** the intact records load
- **AND** the torn bytes stand in `<epoch>.torn` under the line `# quarantined torn record`
- **AND** the epoch file holds only the intact records

#### Scenario: Damage in the middle
- **WHEN** a record that is not the last of its file does not parse
- **THEN** it is damage by hand — an honest error, nothing is quarantined

### Requirement: The verify call heals nothing
The machine SHALL refuse a torn tail as damage when the journal is opened read-only.

#### Scenario: The re-proof meets a torn tail
- **WHEN** the verify call opens a journal with a torn last record
- **THEN** the call answers the damage line and exits 1
- **AND** writes nothing
