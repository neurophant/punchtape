# The Canon Specification

## Purpose

Everything the machine prints as law comes from one source: the
canon, a file embedded in the binary. It holds the contract with its
two mirrors, the document template, the reference page, an example,
the map that binds every enforced rule to a printed law, and the
environment rule. The zone's three teaching pages are generated from
it; the machine's own vocabulary of law ids is read from it. This
capability is what the canon is, what the machine takes from it at
run time, and what the contract it prints says.

## Requirements

### Requirement: The canon is one embedded source
The machine SHALL carry its canon inside the binary and SHALL parse it once, on first use.

#### Scenario: One parse
- **WHEN** the machine reads the canon many times in one launch
- **THEN** it reads one parsed copy that nothing mutates

#### Scenario: A canon that does not parse
- **WHEN** the source cannot be decoded strictly
- **THEN** the machine refuses to carry it — a broken canon is a build failure, never a running machine

### Requirement: The canon holds every printed word
The machine SHALL read from the canon the contract in English with its two mirrors, the document template, the reference page in English with its two mirrors, the example, the law map, and the environment rule.

#### Scenario: The English text rules
- **WHEN** a mirror and the English contract disagree
- **THEN** the English text is the law and the mirror is data for the humans who read that language

### Requirement: The zone carries the English pages alone
The machine SHALL generate the zone's `contract.md`, `template.yaml` and `reference.md` from the canon's three English texts.

#### Scenario: No mirror in the zone
- **WHEN** the teaching pages are written
- **THEN** no file of the zone carries the Russian or the Chinese text

### Requirement: The contract prints where no instance stands
The machine SHALL print the canon's contract, whole, at a first contact and for a zone that stands without a journal.

#### Scenario: The terminal's full-page exception
- **WHEN** no file channel exists yet
- **THEN** the law itself is the answer, in the terminal

### Requirement: The law ids are read from the contract
The machine SHALL take the ids of the laws from the contract's own lines that begin `law:`, and SHALL resolve every citation of a law against that list alone.

#### Scenario: The eight laws
- **WHEN** the ids are read
- **THEN** they are `law:demand`, `law:document`, `law:paths`, `law:claims`, `law:proof`, `law:candor`, `law:done` and `law:your-tree`, in that order

#### Scenario: A spelling that is not printed
- **WHEN** a note cites `law:example`
- **THEN** the citation resolves to nothing

### Requirement: The contract states the machine in one order
The machine SHALL print the contract as its title, the instruction to start, the call, the cycle, the eight laws, the zone files, and the agent's duties.

#### Scenario: The start instruction
- **WHEN** the contract prints for a launch that has no instance
- **THEN** it opens with one sentence saying that nothing was created and how to start

#### Scenario: The zone files line
- **WHEN** the contract names the zone's files
- **THEN** it separates the pages the agent writes from the machine's own and names the journal as never edited

#### Scenario: The terminal's line and the wait
- **WHEN** the contract names the terminal's one line
- **THEN** it says that what the machine says while it works goes to the error stream

### Requirement: The duties are printed and not enforced
The machine SHALL print the agent's duties and SHALL enforce none of them.

#### Scenario: The words alone
- **WHEN** an agent breaks a duty — declaring a row that does not touch its claimed lines, or marking a line that orders work
- **THEN** the machine raises no refusal
- **AND** the human reads the judgment on the spec pages and re-proves the zone with the verify call

#### Scenario: What the duties name
- **WHEN** the duties print
- **THEN** they name the row that must run the code it claims, the stream that carries the human's words alone, the agent's own marks and reasons, the journal that is never written, the closed machine, the verify call that belongs to the human, and the row that cannot be earned green

### Requirement: The environment rule names the base
The machine SHALL take the names of the commands' base environment from the canon's environment rule.

#### Scenario: Two names
- **WHEN** the rule is read
- **THEN** the base is `PATH` and `HOME`

### Requirement: The reference page names every door
The machine SHALL carry a reference page of one entry a door — the call, the stream, the document, the intents, the registry, the behaviors, the replacement, the merge, the execution, the universe, the verdict, the faces, the environment, the damage, the constants and the combinations — behind an index line.

#### Scenario: The reference in the zone
- **WHEN** an agent needs a door of the machine
- **THEN** `reference.md` states it on one page, always under hand

### Requirement: A canon that would lie fails the build
The machine SHALL be built only from a canon whose example passes the validation and runs green, and whose law map binds every enforced rule to a printed law.

#### Scenario: The self-validation
- **WHEN** the machine is built with an example that does not validate
- **THEN** the build fails and no binary carries the lie
