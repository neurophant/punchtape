# The Document Specification

## Purpose

All work enters the machine through one door: a document written to
the zone's submission slot, `inbox.yaml`. The document is the agent's
intent in one format — what the human's lines mean, what stands as
proof, what is crossed out and why. This capability is the document
as bytes: what the slot does when a file stands in it, what the
decoder refuses before a single field is read, how a document becomes
the one spelling the machine compares and journals, how large a
document may be, and the two-word completion act that is a document
of its own kind. The laws of what a document says live in the five
capabilities beside this one.

## Requirements

### Requirement: The slot is one file
The machine SHALL read submissions from `.punchtape/inbox.yaml` alone, and SHALL read it only when it stands.

#### Scenario: An empty slot
- **WHEN** no `inbox.yaml` stands in the zone
- **THEN** the run has no submission step and proceeds over the standing corpus

#### Scenario: A waiting submission
- **WHEN** `inbox.yaml` stands
- **THEN** the state page says `queue: submission waiting` until the run takes it

### Requirement: The slot has three answers
The machine SHALL answer a document in one of three ways: accepted, and the file leaves the slot; refused, and the file stays in place; or the completion act, which rides the run.

#### Scenario: Accepted
- **WHEN** the document passed every rule
- **THEN** the machine merges it into the corpus and removes `inbox.yaml`

#### Scenario: Refused
- **WHEN** the document broke a rule
- **THEN** the corpus does not move and `inbox.yaml` stands untouched, to be fixed in place

### Requirement: The document is one YAML file
The machine SHALL decode the slot as exactly one YAML document and SHALL refuse a second document in the same file.

#### Scenario: Two documents in one file
- **WHEN** the file carries a second document behind a `---` line
- **THEN** the submission is refused with the fact `exactly one document expected, found 2`

### Requirement: The decode refuses every trap of the format
Before any field is read the machine SHALL walk the parsed document and refuse anchors, aliases, tags and merge keys. The bytes are never scanned ahead of the parser: a tab in indentation is the parser's own refusal, and the content of a block scalar may carry any character.

#### Scenario: An anchor or an alias
- **WHEN** the file spells `&name` or `*name`
- **THEN** the submission is refused with `anchor &name: anchors are refused` or `alias *name: aliases are refused`

#### Scenario: A tag
- **WHEN** the file spells a tag on a node
- **THEN** the submission is refused with `tag <tag>: tags are refused`

#### Scenario: A merge key
- **WHEN** the file spells `<<:`
- **THEN** the submission is refused with `merge key <<: merge keys are refused`

#### Scenario: A tab in indentation
- **WHEN** a line's indentation opens with a tab
- **THEN** the submission is refused with the parser's own words — the place in brackets and the tab it found, the tab itself inside quotes — for instance `[3:1] found character '<tab>' that cannot start any token`

#### Scenario: A tab inside a block line
- **WHEN** a block scalar's line carries a tab after its indentation
- **THEN** the submission reads, and the tab is content

#### Scenario: A tab before a list entry
- **WHEN** a line indents a block sequence entry with spaces and then a tab
- **THEN** the parser reads the entry — the machine adds no scan of its own over the parser's answer

### Requirement: The writer emits only what the reader reads
The machine SHALL write a string plain only where its plain spelling reads back to the very same value, and SHALL write every other string — several lines, a tab, a carriage return, a spelling the format gives another meaning — quoted with its escapes, never as a block.

#### Scenario: A pin with tab-indented lines
- **WHEN** a behavior's pinned output carries lines beginning with a tab
- **THEN** its canonical bytes hold the pin as one quoted line
- **AND** the reader decodes it to the very pin

#### Scenario: A lone carriage return
- **WHEN** a pin, a command or a record's fact carries a carriage return
- **THEN** it is written quoted and reads back as it was

#### Scenario: A spelling with another meaning
- **WHEN** a string is spelled like a number, a boolean, a null or a float the format names
- **THEN** it is written quoted and reads back as the string it is

#### Scenario: A sign of the format at the string's edge
- **WHEN** a string opens with the explicit key's `? `, or a key closes with the merge key's `<<`
- **THEN** it is written quoted and reads back as the string it is

#### Scenario: Over generated values
- **WHEN** behaviors and records are built over generated strings — control characters, line separators, the format's signs
- **THEN** each marshals and decodes to an equal value

### Requirement: The decode refuses what the shape does not carry
The machine SHALL refuse an unknown field, a duplicate key and a command spelled neither as a string nor as a list of strings.

#### Scenario: An unknown field
- **WHEN** the document carries a field the shape does not name
- **THEN** the submission is refused, the fact naming the field

#### Scenario: A command of the wrong shape
- **WHEN** a `run` is a number or a map
- **THEN** the submission is refused with `run: one command — a string line or an argv list`

#### Scenario: An argv of the wrong kind
- **WHEN** an argv list holds a non-string or is empty
- **THEN** the submission is refused with `run: an argv list carries strings only` or `run: an argv list must carry at least one word`

### Requirement: A broken decode is a refusal, not a crash
The machine SHALL answer any decode failure as one refusal whose place is the slot file itself and whose law is `law:document`, and the document SHALL stay in the slot.

#### Scenario: The refusal line
- **WHEN** the file does not decode
- **THEN** the report carries `.punchtape/inbox.yaml: <the decoder's first line> (law:document)`

### Requirement: The document carries twelve fields
The machine SHALL read a document as the fields `done`, `intents`, `work`, `build`, `remove`, `requirements`, `not-a-requirement`, `uncovered-lines`, `open`, `behaviors`, `notes` and `mandate`, every one optional.

#### Scenario: An empty document
- **WHEN** the file is an empty mapping
- **THEN** it decodes and is judged by the rules of an ordinary submission — among them the non-empty narrative

### Requirement: One document has one canonical spelling
The machine SHALL bring every document to one canonical form — two-space indentation, lists indented under their key, map keys sorted, fields in their declaration order — and SHALL compare and journal only that form.

#### Scenario: Two spellings, one document
- **WHEN** a submission is re-indented, re-quoted or its keys reordered
- **THEN** it is the same submission as the original
- **AND** its canonical bytes are identical

#### Scenario: A command keeps its author's spelling
- **WHEN** a command was spelled as a shell line or as an argv list
- **THEN** the canonical bytes keep that form
- **AND** the same words spelled the other way are a different command

### Requirement: A document is bounded
The machine SHALL refuse a document larger than 524288 bytes, measuring the file's size before reading it and the read's own length after.

#### Scenario: A giant inbox
- **WHEN** `inbox.yaml` carries more than 524288 bytes
- **THEN** the submission is refused with `the document is bounded — 524288 bytes, this one carries <n>`
- **AND** not a byte of it enters the machine

#### Scenario: The file grew between the look and the read
- **WHEN** the file was small at the size check and large when read
- **THEN** the read's own length answers the same refusal

### Requirement: The slot is read once
The machine SHALL read and parse the slot once per run, and SHALL let the tree-lock question and the submission's own handling see that same parse.

#### Scenario: A file replaced mid-run
- **WHEN** the slot file changes after the run read it
- **THEN** the run judges the bytes it read, never the later ones

### Requirement: The slot that cannot be read stops the run
The machine SHALL answer an `inbox.yaml` it cannot read with one error line and exit 1.

#### Scenario: An unreadable slot
- **WHEN** the slot file exists and the read fails
- **THEN** the machine prints `punchtape: <error>` and exits 1

### Requirement: The completion act is exactly two words
The machine SHALL read a document holding exactly `done: true` and nothing else as the completion act, and SHALL refuse any other field beside the flag.

#### Scenario: The bare act
- **WHEN** `inbox.yaml` holds `done: true` alone
- **THEN** the act rides the run, and the verdict step decides its outcome

#### Scenario: A field beside the flag
- **WHEN** the done document carries any other field
- **THEN** the submission is refused with `done: a done document carries only done: true`

### Requirement: The act leaves the slot after the journal
The machine SHALL remove the done document from the slot only after the journal carries the act's outcome.

#### Scenario: A run that dies before the verdict lands
- **WHEN** the machine stops after taking the act and before the journal carries it
- **THEN** the document still stands in the slot
- **AND** the next run takes the same act again

#### Scenario: The corpus is empty
- **WHEN** the act meets a corpus without behaviors
- **THEN** no verdict is recorded, the report says `verdict: refused — the corpus is empty`
- **AND** the document leaves the slot
