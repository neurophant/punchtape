# The Corpus Images Specification

## Purpose

Two images of the standing corpus are written for two readers.
`corpus.yaml` is for the machine and for tools: the standing document
in the canonical bytes, healed at every run's end. The spec pages are
for the human: an index and one small page a behavior, carrying the
story, the demands it answers, the claims with their digests, the rows
with their proof standings, and the commands that re-run them. The
tree of pages is an image of the standing corpus and nothing else — a
retired behavior's page leaves with it.

## Requirements

### Requirement: The corpus image is the canonical bytes
The machine SHALL keep `corpus.yaml` equal to the canonical bytes of the standing document — its build, its requirements in registry order, its markers, exclusions and orders, and its behaviors in corpus order.

#### Scenario: An empty corpus
- **WHEN** no submission was ever accepted
- **THEN** the file holds exactly `{}`

#### Scenario: The image heals
- **WHEN** the file's bytes differ from the canonical bytes at a run's end
- **THEN** the file is rewritten

### Requirement: The spec index lists every behavior
The machine SHALL write `spec/index.md` as `# punchtape spec — run <N>` followed, when behaviors stand, by one line each — `- <id> — <name> — <standing>`.

#### Scenario: The index
- **WHEN** behaviors stand
- **THEN** each line's standing is `green` when every row of the behavior stands green, and `not green` otherwise

#### Scenario: No behavior
- **WHEN** the corpus carries no behavior
- **THEN** the index holds the single word `empty`

### Requirement: One page a behavior
The machine SHALL write one page per behavior at `spec/<id>.md`, headed `# <id> — <name>` and carrying the run's number.

#### Scenario: An id with slashes
- **WHEN** a behavior's id is `tool/build`
- **THEN** its page stands at `spec/tool/build.md`

### Requirement: A page carries its sections in one order
The machine SHALL write a page's sections as `Story`, `Demands`, `Claims`, `Rows` and `Verify`, in that order.

#### Scenario: The story and the demands
- **WHEN** the page renders
- **THEN** `Story` carries the behavior's prose
- **AND** `Demands` lists each covered requirement as `- <id> (lines <lines>): <prose>`

#### Scenario: The claims
- **WHEN** the page renders
- **THEN** `Claims` lists each claim as `- <range> — <twelve hex digits of the range's digest>`

### Requirement: A proof row is marked
The machine SHALL head a row that pins exact bytes `## row <i> — PROOF` and any other row `## row <i>`.

#### Scenario: The row's lines
- **WHEN** a row renders
- **THEN** it carries `command: <the command>`, its expectation spelled as `exit:`, `stdout:` and `file <path>:`, and `proof: <standing> (<twelve hex digits or none>)`

### Requirement: The verify commands are listed
The machine SHALL list under `Verify` one line a row with its command, the proof rows and the commentary alike.

#### Scenario: Re-running by hand
- **WHEN** a human wants to run a behavior's checks
- **THEN** the page hands every command in order

### Requirement: Retired pages leave
The machine SHALL remove the page of every behavior that no longer stands in the corpus.

#### Scenario: A behavior retired
- **WHEN** a behavior is removed
- **THEN** its page is gone after the next run
