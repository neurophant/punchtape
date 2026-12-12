# The Intents Specification

## Purpose

Every new line of the stream asks for something. An intent is the
agent's declaration of what: which lines, which of the six outcomes,
and the retelling of the line in the agent's own words. The outcome
decides what carries the line from then on — a requirement, a marker,
an open order, a text or a command — and the carrier must stand in
the same document. This capability is the six outcomes, the law of
declaration, the carriers, and one consequence that reaches beyond
the document: under three of the outcomes the working tree is not
allowed to move.

## Requirements

### Requirement: An intent declares lines and an outcome
The machine SHALL read an intent as a non-empty list of demand lines, one outcome, a non-empty prose retelling, and the carrier the outcome asks for.

#### Scenario: An intent without lines
- **WHEN** an intent's `lines` is empty
- **THEN** the submission is refused with `intents[<i>].lines: the list is empty — an intent declares at least one line`

#### Scenario: An intent without a retelling
- **WHEN** an intent's `prose` is blank
- **THEN** the submission is refused with `intents[<i>].prose: the prose is empty — retell the line in human words`

### Requirement: There are six outcomes
The machine SHALL accept exactly the outcomes `answer`, `execute`, `describe`, `work`, `mark` and `ask`.

#### Scenario: An unknown outcome
- **WHEN** an intent names anything else
- **THEN** the submission is refused with `intents[<i>].outcome: "<text>" is not one of answer, execute, describe, work, mark, ask`

### Requirement: An answer carries its text on the intent
The machine SHALL require a non-empty `text` on an `answer` intent, and SHALL refuse `text` on any intent of another outcome.

#### Scenario: An answer without words
- **WHEN** an `answer` intent's `text` is blank
- **THEN** the submission is refused with `intents[<i>].text: an answer intent carries its text — the answering words ride the intent`

#### Scenario: Text on the wrong outcome
- **WHEN** a `work` intent carries a `text`
- **THEN** the submission is refused with `intents[<i>].text: text rides an answer intent only`

### Requirement: An execution carries its command on the intent
The machine SHALL require a `run` on an `execute` intent, and SHALL refuse `run` on any intent of another outcome.

#### Scenario: An execution without a command
- **WHEN** an `execute` intent carries no `run`
- **THEN** the submission is refused with `intents[<i>].run: an execute intent carries its command`

#### Scenario: A command on the wrong outcome
- **WHEN** a `describe` intent carries a `run`
- **THEN** the submission is refused with `intents[<i>].run: run rides an execute intent only`

### Requirement: Work and describe ride a requirement
The machine SHALL require, for every line of a `work` or `describe` intent, a requirement whose lines carry it — one standing after this submission's merge, this same document's or an earlier one.

#### Scenario: A work line without a requirement
- **WHEN** a `work` intent names a line that no requirement's lines carry
- **THEN** the submission is refused with `intents[<i>]: outcome work names no requirement on <line> — a work line is claimed by a requirement: one whose lines carry it, this same document`

### Requirement: Mark rides a marker
The machine SHALL require, for every line of a `mark` intent, a not-a-requirement marker of the same document standing on it.

#### Scenario: A mark without a marker
- **WHEN** a `mark` intent names a line no marker of the document claims
- **THEN** the submission is refused with `intents[<i>]: outcome mark names no marker on <line> — a mark line is claimed by a marker: a not-a-requirement entry with its lines and reason, this same document`

### Requirement: Ask rides an awaiting order
The machine SHALL require, for every line of an `ask` intent, an open order of the same document, in the state `awaiting`, riding that line.

#### Scenario: An ask without its order
- **WHEN** an `ask` intent names a line no awaiting order of the document rides
- **THEN** the submission is refused with `intents[<i>]: outcome ask names no awaiting order on <line>: an open entry with state awaiting on its demand, this same document`

### Requirement: The declaration stands per line
The machine SHALL journal, for each declared line, its outcome, the retelling and the corpus version that declared it, and SHALL show them on the trace page.

#### Scenario: The trace of a declared line
- **WHEN** the trace page renders a line that carries an outcome
- **THEN** the line reads `├─ intent: <outcome> — «<retelling>»`

### Requirement: The tree does not move under three outcomes
The machine SHALL lock the working tree for a run whose submission declares intents, none of them `work`, and declares or stands under no build.

#### Scenario: A locked run
- **WHEN** a submission of `answer`, `execute`, `describe`, `mark` or `ask` intents is accepted
- **THEN** the machine digests the counted tree before the submission lands and again after the rows ran

#### Scenario: A build is work
- **WHEN** a build stands in the corpus or is declared by the submission
- **THEN** the run is not locked — a build's artifacts are legal work

#### Scenario: No intents, no lock
- **WHEN** the submission declares no intent, the completion act included
- **THEN** the run is not locked

### Requirement: A moved tree is a journaled fact
The machine SHALL journal, as one `tree-lock` record carrying both digests, a locked run whose tree digest differs at the end from its value at the start.

#### Scenario: The record
- **WHEN** the before and after digests differ
- **THEN** a `tree-lock` record lands with the two digests
- **AND** the hold stands until the tree returns or the change is declared as work

### Requirement: The hold lifts two ways
The machine SHALL stop holding the verdict once the tree's digest returns to the recorded one, or once a submission carrying a `work` intent is accepted.

#### Scenario: The bytes come back
- **WHEN** the tree's digest equals the `before` digest of the record again
- **THEN** the hold no longer blocks a verdict

#### Scenario: The change becomes work
- **WHEN** an accepted submission carries a `work` intent
- **THEN** the standing hold is cleared
- **AND** that submission arms no lock itself

### Requirement: The lock digests the counted tree
The machine SHALL measure the locked tree over the zone's declared universe alone.

#### Scenario: A file outside the universe moves
- **WHEN** a locked run changes a file the universe does not count
- **THEN** no fact is journaled
