# The Merge Specification

## Purpose

The corpus is never replaced — it is merged, submission by
submission. The merge laws are what keeps the corpus cheap to grow:
a submission lists only what it adds or changes, the rest stands.
Every part merges by its own key, a listed part replaces its standing
twin whole, and standing work is never replaced or retired without a
mandate naming the demand line that ordered it. This capability is
the merge of behaviors and their rows, the remove list, the mandate,
and the sequence in which an accepted submission lands in the journal
and moves the standing.

## Requirements

### Requirement: A listed behavior replaces its standing head
The machine SHALL merge a submitted behavior onto the standing one of the same id by replacing its head — name, prose, claims and covers — whole.

#### Scenario: A behavior restated
- **WHEN** a submission lists a behavior whose id already stands
- **THEN** the corpus carries the submitted name, prose, claims and covers
- **AND** nothing of the old head remains

### Requirement: Rows merge by run
The machine SHALL merge a behavior's rows by their command: a submitted command that stands replaces that whole row in place, a new command appends after the standing rows, and a row the submission does not list stands untouched.

#### Scenario: A row's expectation corrected
- **WHEN** a submission lists a row whose command already stands in the behavior
- **THEN** the new expectation replaces the old one at the row's place
- **AND** no partial patch exists — the whole row is the submitted one

#### Scenario: A new check
- **WHEN** a submission lists a row whose command the behavior never carried
- **THEN** the row appends after the standing ones

#### Scenario: Unlisted rows stand
- **WHEN** a submission lists a behavior and names only some of its standing commands
- **THEN** the other rows remain as they were

#### Scenario: A row's place never moves
- **WHEN** rows merged in any order
- **THEN** each row's place — its key in the journal — is the place it had or the next free one

### Requirement: A row retires only with its behavior
The machine SHALL offer no way to remove a single standing row: a row leaves only when its whole behavior is retired and added again.

#### Scenario: Removing one row
- **WHEN** the author wants a standing row gone
- **THEN** the way is one document that removes the behavior under its mandate and lists it again without that row

### Requirement: Remove and re-add starts fresh
The machine SHALL treat a behavior removed and listed again in one submission as a new behavior, its standing rows gone.

#### Scenario: A behavior rebuilt
- **WHEN** one submission names a behavior in `remove` and lists it under `behaviors`
- **THEN** the corpus carries exactly the submitted behavior with exactly the submitted rows

### Requirement: Replaced standing work carries a mandate
The machine SHALL refuse a submission that replaces a standing behavior or removes standing work and names no mandate.

#### Scenario: A silent replacement
- **WHEN** a submission lists a behavior whose id stands, or removes a standing part, and carries no `mandate`
- **THEN** the submission is refused with `mandate: the submission replaces standing behaviors without a mandate — name the demand lines that ordered it`

### Requirement: A mandate names the line and the target
The machine SHALL read a mandate entry as a demand line that stands in the stream and a standing thing this very submission replaces.

#### Scenario: A line the stream does not carry
- **WHEN** a mandate's `line` names no line of the stream
- **THEN** the submission is refused with `mandate[<i>].line: the demand stream carries no line <line>`

#### Scenario: A target that stands nowhere
- **WHEN** a mandate's `target` names nothing the corpus carries
- **THEN** the submission is refused with `mandate[<i>].target: "<id>" stands nowhere — the mandate names what it permits to replace`

#### Scenario: A target this submission leaves alone
- **WHEN** a mandate's `target` stands but this submission does not replace it
- **THEN** the submission is refused with `mandate[<i>].target: "<id>" is not replaced by this submission — the mandate names what it permits to replace`

### Requirement: The remove list names standing things
The machine SHALL accept a remove key only as a requirement id, a behavior id, a demand line `D<n>` or a line range `path:first-last`, and only when the thing it names stands.

#### Scenario: A spelling of no family
- **WHEN** a remove key is none of the four
- **THEN** the submission is refused with `remove[<i>]: the key must be a requirement id, a behavior id, a demand line D<n> or a line range path:first-last`

#### Scenario: A requirement that does not stand
- **WHEN** a remove key is a requirement id the corpus does not carry
- **THEN** the submission is refused with `remove[<i>]: the corpus carries no requirement "<id>"`

#### Scenario: A behavior that does not stand
- **WHEN** a remove key is a behavior id the corpus does not carry
- **THEN** the submission is refused with `remove[<i>]: the corpus carries no behavior "<id>"`

#### Scenario: A line with no marker and no order
- **WHEN** a remove key is a demand line on which neither a marker nor an order stands
- **THEN** the submission is refused with `remove[<i>]: the corpus carries no marker or order on <line>`

#### Scenario: An exclusion that does not stand
- **WHEN** a remove key is a line range no standing exclusion carries
- **THEN** the submission is refused with `remove[<i>]: the corpus carries no exclusion "<range>"`

### Requirement: Removing a requirement re-opens its lines
The machine SHALL let a removed requirement's lines go free, and SHALL demand that the same submission clear every cover of it.

#### Scenario: A dangling cover
- **WHEN** a submission removes a requirement a standing behavior still covers, and does not list that behavior
- **THEN** the submission is refused with `<behavior>.covers[<j>]: the behavior covers "<requirement>" — no requirement "<requirement>" stands after this submission — keep it standing or drop the cover, this same submission`

#### Scenario: The line after the removal
- **WHEN** a requirement is removed
- **THEN** the lines it took are unresolved until a requirement or a marker carries them again

### Requirement: Removing a line's key clears the line
The machine SHALL retire, on a remove key naming a demand line, both the marker standing on it and the order riding it, and on a line-range key the exclusion of that range.

#### Scenario: A marker leaves whole
- **WHEN** a remove key names one line of a marker that spans several
- **THEN** the whole marker leaves

### Requirement: Acceptance lands in one order
The machine SHALL land an accepted submission in this order: the document's and the merged behaviors' bytes into the object store, a rotation of the journal's epoch, the submission record, the stream's own record, and only then the standing's move.

#### Scenario: The standing follows the journal
- **WHEN** the journal carries the submission
- **THEN** the standing moves: the corpus version rises by one, the registry and the behaviors merge, the accepted count rises, and the notes join the standing's notes

### Requirement: The corpus version counts accepted submissions
The machine SHALL raise the corpus version by one at every accepted submission, from zero before any.

#### Scenario: The first submission
- **WHEN** the first submission is accepted
- **THEN** the corpus stands at version 1

### Requirement: Behaviors keep their first-seen order
The machine SHALL order the corpus's behaviors by the order their ids first stood, each living id once.

#### Scenario: A behavior retired and re-added
- **WHEN** a behavior is removed and a later submission adds it again
- **THEN** it stands at the end of the order, as the first-seen newcomer

#### Scenario: Remove and re-add in one document
- **WHEN** one submission removes a behavior and lists it again
- **THEN** its content starts fresh and its place in the order stays where it first stood

### Requirement: An absent field changes nothing
The machine SHALL leave untouched every part of the corpus a submission does not name — the build included.

#### Scenario: A submission without a build
- **WHEN** a submission carries no `build` field
- **THEN** the standing build command remains

#### Scenario: A build declared
- **WHEN** a submission carries a non-empty `build`
- **THEN** it replaces the standing build command

#### Scenario: A blank build
- **WHEN** a submission carries a `build` that is blank
- **THEN** the submission is refused with `build: the build command is empty — delete the line to keep the standing one`
