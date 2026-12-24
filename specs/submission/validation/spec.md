# The Validation Specification

## Purpose

Before a document moves the corpus, the machine judges it against the
whole rule set. Every broken rule becomes one refusal — the exact
field, the measured fact, and the law it broke — and a refused
submission changes nothing: its bytes write nowhere, it stays in the
slot, and the author fixes the named place. This capability is the
shape of a refusal, the order in which the gates speak, what the
machine does with a refused submission, and the vocabulary of law ids
every refusal is cited in.

## Requirements

### Requirement: A refusal names the field, the fact and the law
The machine SHALL spell every broken rule as one line: the field's place in the document, the measured fact, and the id of the law it broke.

#### Scenario: The refusal line
- **WHEN** a document breaks a rule
- **THEN** its refusal reads `<field>: <fact> (<law>)`

#### Scenario: No reading of the author's intent
- **WHEN** a refusal is written
- **THEN** it names the place, the fact and the law, the fact free to restate what the law asks
- **AND** the machine never reads the author's intent and never repairs the document for the author

### Requirement: The law ids come from the contract
The machine SHALL cite in a refusal only a law id the contract prints, and SHALL resolve every cited law against the contract's own law headers.

#### Scenario: The six cited laws
- **WHEN** a submission is refused
- **THEN** its refusals cite `law:demand`, `law:document`, `law:paths`, `law:claims`, `law:proof` or `law:candor`

#### Scenario: A reference to a law
- **WHEN** a note or an exclusion cites a law
- **THEN** the reference resolves only if the contract prints an id equal to it

### Requirement: Every broken rule speaks
The machine SHALL collect every refusal a submission earns and answer them together, one line each.

#### Scenario: Two faults in one document
- **WHEN** a document breaks two rules
- **THEN** the report carries both refusals, in the gates' order

### Requirement: The gates speak in one order
The machine SHALL judge a submission in this order: the decode; the completion act's shape; the demand spellings that run past the stream; a new order's spelled birth size; then the intents, the narrative, the build, the list ceilings, the notes, the requirements, the markers, the exclusions, the orders, the mandate, the behaviors and their rows, the remove list; then the held claims, the hanging covers and the closing of orders.

#### Scenario: A document with a broken intent and a broken row
- **WHEN** a submission carries an intent without a retelling and a behavior without a pinned row
- **THEN** the intent's refusal is listed before the behavior's

#### Scenario: A spelling past the stream
- **WHEN** a marker's line, a remove key or an order's demand names a line beyond the stream
- **THEN** the submission is refused at that field with `the range names line D<line> past the stream's <count> lines`

#### Scenario: A new order that spells its birth size
- **WHEN** an order whose pair never stands carries `opened-at-lines`
- **THEN** the submission is refused at that field, no other gate speaking, with `open[<i>].opened-at-lines: the birth size is the machine's own fact — a new order carries none; delete the field`

### Requirement: A refused submission writes nothing
The machine SHALL let a refused submission move neither the corpus, nor the standing, nor the slot file's bytes.

#### Scenario: The corpus after a refusal
- **WHEN** a submission is refused
- **THEN** the corpus version, the behaviors and the registry stand as they did
- **AND** `inbox.yaml` carries exactly the bytes the author wrote

### Requirement: A refusal is a journaled fact
The machine SHALL journal every refusal, as one `refusal` record carrying the whole list, before any page of the zone is written.

#### Scenario: The record before the faces
- **WHEN** a submission is refused
- **THEN** a `refusal` record lands in the journal
- **AND** the refused count on the state page rises by one

### Requirement: A refused run stops there
The machine SHALL end the run at a refusal: no execution, no build and no row runs, and the exit code is 0.

#### Scenario: Nothing executes behind a refusal
- **WHEN** the slot holds a refused document and rows stand stale
- **THEN** the stale rows wait for the next run

### Requirement: The report becomes the refusal list
The machine SHALL rewrite `report.md` for a refusal as one line per refusal followed by one pointer to the slot.

#### Scenario: The refused report
- **WHEN** a submission is refused
- **THEN** `report.md` carries the refusals under the run's header
- **AND** ends with `the submission stays in <inbox.yaml> — fix it there and run again`

### Requirement: The instruction points at the slot
The machine SHALL answer a refusal with one instruction, in the terminal and on the state page: `submission refused — read <report.md>, fix inbox.yaml in place, run again`.

#### Scenario: The terminal line of a refusal
- **WHEN** a submission is refused
- **THEN** the terminal receives `punchtape: run <N> — submission refused — read <report.md>, fix inbox.yaml in place, run again`

#### Scenario: The state page keeps the standing
- **WHEN** a submission is refused
- **THEN** the state page is rewritten over the standing corpus — the queue says a submission waits, the refused count rose

### Requirement: A refusal costs no run number
The machine SHALL not count a refused run among the runs that changed facts.

#### Scenario: The run number after a refusal
- **WHEN** a submission is refused
- **THEN** the run number stands where it stood

### Requirement: The narrative is never empty
The machine SHALL refuse a submission whose `work` narrative is blank.

#### Scenario: No story
- **WHEN** the document's `work` is blank
- **THEN** the submission is refused with `work: the narrative is empty — tell what broke, what was fixed, what was decided`

### Requirement: Every registry list is bounded
The machine SHALL refuse a submission carrying more than sixty-four entries in any one of `intents`, `notes`, `requirements`, `not-a-requirement`, `open` or `uncovered-lines`.

#### Scenario: Over the list ceiling
- **WHEN** a submission carries sixty-five intents
- **THEN** it is refused with `intents: the submission carries 65 intents entries — the ceiling is 64`
