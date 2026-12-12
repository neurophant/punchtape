# The Proof Specification

## Purpose

The machine never asks a command whether it still passes — it asks
whether anything the command depends on has moved. A row's proof is a
seal over three things: the row itself, the lines its behavior stands
on, and the environment the command ran in. While the seal recomposes,
the row is not run again; the moment any part moves, the row is stale
and must earn its standing afresh. This capability is what a proof is
made of, when a row is stale, what it costs to keep a green corpus
green, and when a behavior counts as proven.

## Requirements

### Requirement: A proof seals three things
The machine SHALL compute a row's proof as the SHA-256 of the row's canonical bytes, its behavior's claims digest and the environment hash, each followed by a NUL byte.

#### Scenario: The seal
- **WHEN** a row stands green
- **THEN** the journal holds its proof beside the fact

### Requirement: The claims digest seals the claimed bytes
The machine SHALL compute a behavior's claims digest as the SHA-256 of its sorted `range=digest` entries, one a claim, each range digested by its own bytes.

#### Scenario: The same claims in another order
- **WHEN** a behavior's claims are listed in a different order
- **THEN** the claims digest is the same

#### Scenario: A claimed file read once
- **WHEN** several claims of one behavior name one file
- **THEN** the file is read once for all of them, straight from the disk, never from the walk cache

### Requirement: A green row whose proof stands is kept
The machine SHALL not execute a green row whose recorded proof equals the proof computed now.

#### Scenario: An untouched row
- **WHEN** a run finds a green row whose row, claims and environment all stand
- **THEN** the row is not executed, not read, not touched — its recorded green stands

#### Scenario: The economy of an edit
- **WHEN** one claimed line of one behavior changes
- **THEN** only that behavior's rows go stale
- **AND** every other behavior's green rows are kept

### Requirement: A row is stale in four cases
The machine SHALL treat a row as stale when it never ran, when its recorded proof differs from the proof computed now, when its behavior declares no claims, and under the verify call.

#### Scenario: Never ran
- **WHEN** the journal holds no fact for a row's key
- **THEN** the row is stale

#### Scenario: The row itself changed
- **WHEN** a submission replaced a row's expectation
- **THEN** the row is stale whatever its last standing was

#### Scenario: A claimless behavior
- **WHEN** a behavior carries no claims
- **THEN** its rows are stale on every run, honestly — they stand on nothing that can be sealed

#### Scenario: The re-proof
- **WHEN** the verify call runs
- **THEN** every row of the corpus is stale to it, the journal's green facts not counting

### Requirement: A red row obeys the same law
The machine SHALL re-run a standing red row exactly when its proof moves, and never let a red fact pass for done.

#### Scenario: A red row with nothing changed
- **WHEN** a run finds a red row whose proof stands
- **THEN** the row is not re-run
- **AND** the verdict reads its status and blocks on it

### Requirement: A stale row runs on the next run
The machine SHALL execute every stale row on the next run that reaches the rows, and SHALL count them in the instruction.

#### Scenario: The stale count
- **WHEN** stale rows stand and nothing is red
- **THEN** the instruction reads `<n> row(s) stale — run again to execute them`

### Requirement: A green pinned row proves the behavior
The machine SHALL count a behavior proven when at least one of its pinned rows stands green on the fingerprints computed now.

#### Scenario: A behavior without a green pin
- **WHEN** none of a behavior's pinned rows is green on the current fingerprints
- **THEN** the behavior is named among `behaviors without a green pinned row`
- **AND** the verdict blocks on it

#### Scenario: Green rows that are all commentary
- **WHEN** a behavior's rows are green but none pins bytes
- **THEN** the behavior is not proven — green over an unpinned behavior is not coverage

### Requirement: The corpus is proven when every row is
The machine SHALL count the corpus proven only when every row of every behavior stands green with a proof equal to the one computed now.

#### Scenario: One row behind
- **WHEN** one row of the corpus is red, stale or green over an old proof
- **THEN** the corpus is not proven

### Requirement: The claims are measured twice
The machine SHALL measure the claims once ahead of the execution and once after it, judge the proofs on the first map and the tree's drift on the second.

#### Scenario: A row that edits its own claimed file
- **WHEN** a row lawfully changes a line its behavior claims
- **THEN** the row's proof is judged against the tree as the run found it
- **AND** the state page's digests describe the tree as the run left it

### Requirement: A row is known by its behavior and its place
The machine SHALL key every row fact as `<behavior id>/<row index>` and SHALL identify the row's bytes by their digest.

#### Scenario: The key in the journal
- **WHEN** a row's fact is written
- **THEN** it carries the key, the digest of the row's canonical bytes, its status, its exit code and its proof
