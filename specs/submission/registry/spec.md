# The Registry Specification

## Purpose

The registry is the corpus's account of the human's words: what each
line came to mean and what was set aside. It holds four kinds of
parts. A requirement makes a demand specific. A marker declares a
line to be no requirement at all, with a reason. An exclusion crosses
out lines of the tree that no check reaches, loudly. An order is a
question standing before the human. Beside them ride the author's
notes — free text the machine carries and never reads. Every part is
the agent's judgment, written down so the human can weigh it.

## Requirements

### Requirement: A requirement makes a demand specific
The machine SHALL read a requirement as an id, the demand lines it takes, and a prose statement of exactly what they ask.

#### Scenario: The id's alphabet
- **WHEN** a requirement id is not `R` followed by letters, digits and dots
- **THEN** the submission is refused with `requirements[<i>].id: the id must be R followed by letters, digits and dots`

#### Scenario: No id
- **WHEN** a requirement's `id` is empty
- **THEN** the submission is refused with `requirements[<i>].id: the id is empty`

#### Scenario: An id twice in one submission
- **WHEN** two requirements of one submission share an id
- **THEN** the submission is refused with `requirements[<i>].id: the id "<id>" appears twice in one submission`

#### Scenario: A requirement without lines
- **WHEN** a requirement's `lines` is empty
- **THEN** the submission is refused with `requirements[<i>].lines: the list is empty — a requirement claims at least one line`

#### Scenario: A requirement without prose
- **WHEN** a requirement's `prose` is blank
- **THEN** the submission is refused with `requirements[<i>].prose: the prose is empty — unwind the demand lines in human words`

### Requirement: A requirement may refine another
The machine SHALL accept `refines` only when it names a requirement that stands after this submission's merge.

#### Scenario: A parent that does not stand
- **WHEN** `refines` names a requirement neither standing nor listed in this submission
- **THEN** the submission is refused with `requirements[<i>].refines: no requirement "<id>" stands`

#### Scenario: A parent of the same document
- **WHEN** `refines` names a requirement this submission lists
- **THEN** the refinement stands

### Requirement: Requirements merge by id
The machine SHALL replace a standing requirement whole when a submission lists one of the same id, and SHALL keep the first-seen order of the ids.

#### Scenario: A requirement restated
- **WHEN** a submission lists a requirement whose id already stands
- **THEN** the new lines and prose replace the old ones

### Requirement: A marker turns a line away from being a demand
The machine SHALL read a not-a-requirement entry as the lines it marks and a non-empty reason.

#### Scenario: A mark without a reason
- **WHEN** a marker's `reason` is blank
- **THEN** the submission is refused with `not-a-requirement[<i>].reason: the reason is empty — a mark without a reason marks nothing`

#### Scenario: A marker without lines
- **WHEN** a marker's `lines` is empty
- **THEN** the submission is refused with `not-a-requirement[<i>].lines: the list is empty — a marker claims at least one line`

### Requirement: A line is either a demand or not
The machine SHALL refuse a marker standing on a line that a requirement claims after the merge.

#### Scenario: A marker on a requirement's line
- **WHEN** a marker's line is carried by a requirement
- **THEN** the submission is refused with `not-a-requirement[<i>].lines: <line> is claimed by <requirement> — a line is either a demand or not, not both`

### Requirement: Markers merge by their lines
The machine SHALL treat two markers whose parsed line sets are equal as one marker, a listed one replacing the standing one.

#### Scenario: Two spellings of one set
- **WHEN** a standing marker spells `D3, D4` and a submission spells `D4, D3`
- **THEN** they are the same marker

#### Scenario: Marked words are counted once
- **WHEN** two markers share a line
- **THEN** the line counts as one marked word on the state's judgment line

### Requirement: An exclusion marks a real hole
The machine SHALL refuse an exclusion whose range names no line that neither a claim nor the machine itself holds after the merge.

#### Scenario: A mark that marks nothing
- **WHEN** the exclusion's range lies wholly inside claimed or machine-held lines
- **THEN** the submission is refused with `uncovered-lines[<i>]: the range names no uncovered line — a mark that marks nothing is refused`

#### Scenario: A file that does not stand yet
- **WHEN** the exclusion's range names a file the tree does not carry
- **THEN** the range is judged as spelled, since the submission's own rows may create it

### Requirement: An exclusion carries a citing reason
The machine SHALL require of every exclusion a range in the line-range spelling, a non-empty reason, and a non-empty list of references, each a demand line or a law the contract prints.

#### Scenario: A range of the wrong shape
- **WHEN** the exclusion's `range` is not `path:first-last`
- **THEN** the submission is refused with `uncovered-lines[<i>]: "<text>" is not a line range path:first-last`

#### Scenario: No reason
- **WHEN** the exclusion's `reason` is blank
- **THEN** the submission is refused with `uncovered-lines[<i>].reason: the reason is empty — a mark without a reason marks nothing`

#### Scenario: Nothing cited
- **WHEN** the exclusion's `refs` is empty
- **THEN** the submission is refused with `uncovered-lines[<i>].refs: the reason must cite a demand line or a law`

#### Scenario: A reference that is neither
- **WHEN** a reference is neither a line of the stream nor a printed law
- **THEN** the submission is refused with `uncovered-lines[<i>].refs[<j>]: "<text>" is neither a demand line nor a law`

### Requirement: Exclusions merge by range
The machine SHALL replace a standing exclusion whole when a submission lists one of the same range, and SHALL let the range spelling serve as the key that retires it.

#### Scenario: An exclusion restated
- **WHEN** a submission lists an exclusion whose range already stands
- **THEN** its reason and references replace the old ones

### Requirement: An order rides a standing line
The machine SHALL read an open order as a demand line, a non-empty question and a state of `awaiting` or `deferred`.

#### Scenario: A line the stream does not carry
- **WHEN** the order's `demand` names no line of the stream
- **THEN** the submission is refused with `open[<i>].demand: the demand stream carries no line <line>`

#### Scenario: No question
- **WHEN** the order's `question` is blank
- **THEN** the submission is refused with `open[<i>].question: the question is empty — an order awaiting the human names its question`

#### Scenario: An unknown state
- **WHEN** the order's `state` is neither of the two
- **THEN** the submission is refused with `open[<i>].state: the state must be awaiting or deferred`

#### Scenario: A deferral without its reason
- **WHEN** a `deferred` order carries no reason
- **THEN** the submission is refused with `open[<i>].reason: a deferred order carries its reason`

### Requirement: Orders merge by demand and question
The machine SHALL treat the pair of an order's demand and question as its key, keep a repeated pair's standing birth size, and stamp a new pair with the stream's size as the accepted submission leaves it — the field is never the author's.

#### Scenario: An order relisted
- **WHEN** a submission lists an order whose demand and question already stand
- **THEN** its state and reason replace the standing ones
- **AND** its birth size stays the standing one

#### Scenario: A new order
- **WHEN** a submission lists an order whose pair never stood and that carries no `opened-at-lines`
- **THEN** the machine writes the stream's size as the submission leaves it into its birth size, the submission's own lines included

#### Scenario: An order that spells its own birth size
- **WHEN** a new pair arrives with `opened-at-lines` already spelled
- **THEN** the submission is refused with `open[<i>].opened-at-lines: the birth size is the machine's own fact — a new order carries none; delete the field`

### Requirement: An awaiting order holds the verdict
The machine SHALL block every verdict while an order stands in the state `awaiting`.

#### Scenario: A question before the human
- **WHEN** the completion act meets an awaiting order
- **THEN** the report says `verdict: not yet — awaiting order <line>: <question>`

### Requirement: An order closes only over a later human line
The machine SHALL refuse the closing of an awaiting order — its retirement or its relisting out of `awaiting` — unless a line of the stream that arrived after the order's birth is carried, by a requirement's span, a marker, an answer or an execution, and is cited by a decision note of the same submission; the refusal SHALL name the line that was the stream's last at the order's birth and the first line that closes it.

#### Scenario: Closed without an answer
- **WHEN** a submission removes or defers an awaiting order and no later line is both carried and cited
- **THEN** the submission is refused with `open[<i>]: the order was opened when D<n> was the stream's last line and closes only over a human line that entered later — D<n+1> or above; bring the human's answer into demands.md, given its outcome, cited by a decision note`, `<n>` the order's birth size

#### Scenario: An unlisted order stands
- **WHEN** a submission neither lists nor removes an awaiting order
- **THEN** the order stands as it was, and nothing is refused

#### Scenario: An order born with its own line
- **WHEN** the submission that lists a new order also carries the order's demand line for the first time
- **THEN** that line lies at or below the order's birth size, and the closing law refuses a close cited over it alone

### Requirement: A deferred order stays visible forever
The machine SHALL print every deferred order on the state page with its demand, its question and its reason, and SHALL never let it hold a verdict.

#### Scenario: The human said later
- **WHEN** an order stands deferred
- **THEN** `state.md` carries `- <line> — <question> — <reason>` under `deferred orders:`

### Requirement: Notes are carried and never read
The machine SHALL accept a note as one of five kinds — `directive`, `decision`, `exclusion`, `lesson`, `work` — a non-empty text and references that each resolve, and SHALL never interpret it.

#### Scenario: A kind that is not one of the five
- **WHEN** a note's `kind` is anything else
- **THEN** the submission is refused with `notes[<i>].kind: the kind must be one of directive, decision, exclusion, lesson, work`

#### Scenario: No text
- **WHEN** a note's `text` is empty or blank
- **THEN** the submission is refused with `notes[<i>].text: the text is empty`

#### Scenario: A reference that resolves to nothing
- **WHEN** a note's reference is neither a demand line, a standing requirement or behavior, a line range the tree carries, nor a printed law
- **THEN** the submission is refused with `notes[<i>].refs[<j>]: "<text>" resolves to nothing — a reference names a demand, a requirement, a behavior, a line range or a law`

#### Scenario: Notes accumulate in arrival order
- **WHEN** several submissions carry notes
- **THEN** every note stands exactly once on the knowledge page, in the order the submissions arrived
