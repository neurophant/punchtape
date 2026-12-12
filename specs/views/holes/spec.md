# The Hole Ledgers Specification

## Purpose

The state page shows only the first ten files with holes. Two more
files carry the whole arithmetic, each for a different hand.
`holes.md` is the uncapped ledger for the human — every uncovered
line of the tree, file by file. `exclusions-proposal.yaml` is the
machine's own draft for the agent — every standing hole as a ready
exclusion, waiting for a reason. The machine writes the paths; the
judgment stays with the author.

## Requirements

### Requirement: The hole ledger is uncapped
The machine SHALL write every file that carries uncovered lines to `holes.md`, under the header `# punchtape holes — run <N>`, each as `- <path>: <count> (<ranges>)`, the files in sorted order.

#### Scenario: Many files
- **WHEN** more than ten files carry holes
- **THEN** the ledger lists every one of them

#### Scenario: No hole
- **WHEN** the tree carries no uncovered line
- **THEN** the ledger reads `no holes`

### Requirement: The proposal drafts every hole
The machine SHALL write each standing hole to `exclusions-proposal.yaml` as one ready entry under `uncovered-lines:`, with an empty reason and no references.

#### Scenario: A drafted entry
- **WHEN** a hole stands from line 1 to line 40 of `gen/out.go`
- **THEN** the proposal carries `  - {range: "gen/out.go:1-40", reason: '', refs: []}`

#### Scenario: The header
- **WHEN** the proposal is written
- **THEN** its first line reads `# generated from the run's own hole arithmetic — add reasons and refs, drop what you claim`

### Requirement: The proposal never outlives its arithmetic
The machine SHALL remove `exclusions-proposal.yaml` when no hole stands.

#### Scenario: The last hole closed
- **WHEN** a run finds no uncovered line
- **THEN** a proposal that stood is gone

### Requirement: The ledgers read one coverage fact
The machine SHALL write both ledgers from the same coverage the verdict's gate read in that run.

#### Scenario: Never two arithmetics
- **WHEN** the ledgers and the verdict's note are written in one run
- **THEN** they name the same holes
