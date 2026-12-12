# The Stream Specification

## Purpose

The stream is the human's words themselves: the zone file
`demands.md`, open forever, every non-empty line one demand. The
words are the law of the task — the machine takes them from the file,
never from the agent's mouth, and seals the past so that no line,
once journaled, can move. This capability covers the numbering of the
lines, the chain that holds their past, what counts as damage, how
new words enter, and the one grammar in which the machine reads and
spells the lines back.

## Requirements

### Requirement: The stream is one file of the human's words
The machine SHALL read the human's words from `.punchtape/demands.md` alone, a file only the human or the agent writes and the machine never does.

#### Scenario: Words the machine never hears
- **WHEN** the human says something that never reaches the file
- **THEN** the machine cannot know it
- **AND** no page of the zone shows it

### Requirement: Every non-empty line is a demand line
The machine SHALL number the stream's non-empty lines `D1` to `Dn` in file order, each line trimmed of its surrounding whitespace, and SHALL derive the numbering anew from the file's bytes on every run.

#### Scenario: Blank lines frame and carry nothing
- **WHEN** the file holds empty lines between two demands
- **THEN** the two demands are consecutive line numbers
- **AND** the empty lines number nothing

#### Scenario: Surrounding whitespace is not a word
- **WHEN** a demand line gains or loses spaces at its edges
- **THEN** it stays the same line with the same text

### Requirement: The chain seals the past
The machine SHALL hold the stream's journaled past as a chain of links: each link is the SHA-256 of the previous link's value joined with the new lines, the lines joined by single newlines, and the genesis link's previous value is empty.

#### Scenario: The genesis link
- **WHEN** the zone is born
- **THEN** the chain's first link covers all the stream's initial lines

#### Scenario: A later link
- **WHEN** an accepted submission meets new lines at the tail
- **THEN** a new link covers exactly those lines, chained onto the last one

### Requirement: The chain recomputes on every run
The machine SHALL recompute the whole chain over the stream's current bytes as the first step of every run, before anything else happens.

#### Scenario: A touched past line
- **WHEN** a journaled line's text changed
- **THEN** the machine prints `punchtape: zone damaged: the demand stream's past changed`
- **AND** exits with code 1
- **AND** the run never starts

#### Scenario: A shrunken stream
- **WHEN** the stream lost lines so that a link's lines no longer fit, or the file is gone on a born instance
- **THEN** the machine answers the same damage line and exits 1

#### Scenario: An intact past
- **WHEN** every link recomposes over the current bytes
- **THEN** the run proceeds, and the lines past the chain are the tail

### Requirement: New words enter at the tail
The machine SHALL accept new demand lines only after the last journaled line; the lines the chain already holds are immutable.

#### Scenario: Words appended
- **WHEN** a new line is appended to the file
- **THEN** it becomes the next line number
- **AND** waits, unjournaled, for the submission that meets it

### Requirement: The machine takes the tail itself
At an accepted submission the machine SHALL journal the stream's unjournaled lines itself, as one `demand-append` record carrying their count and the new chain value.

#### Scenario: A submission meets new words
- **WHEN** a submission is accepted while the stream carries lines the chain does not hold
- **THEN** the machine appends one link over exactly those lines
- **AND** the agent never transcribes the words

#### Scenario: A submission meets no new words
- **WHEN** a submission is accepted and the chain already holds the whole stream
- **THEN** no link is appended

### Requirement: No new words signs a record
The machine SHALL journal, beside a submission that met no new lines, a `no-new-demands` record carrying the stream's line count and the run's number, and SHALL show it on the state page until the next link lands.

#### Scenario: The signature stands visible
- **WHEN** an accepted submission met no new words
- **THEN** `state.md` carries the line `last no-new-demands: run <N>`
- **AND** the run takes its number `N` at that moment

#### Scenario: The next words clear it
- **WHEN** a later accepted submission meets new lines
- **THEN** the signature leaves the state page

### Requirement: Every new line is declared once
The machine SHALL require every unjournaled line to be declared by exactly one intent of the submission that meets it.

#### Scenario: A line nobody declared
- **WHEN** the submission leaves a new line without an intent
- **THEN** the submission is refused with `intents: the new demand lines <lines> carry no outcome — declare answer, execute, describe, work, mark or ask`

#### Scenario: Two intents on one line
- **WHEN** two intents of one submission declare the same new line
- **THEN** the submission is refused at the second intent with `<line> already carries its outcome — a declared line is not redeclared`

### Requirement: A declared line is never redeclared
The machine SHALL refuse an intent that declares a line which already carries its outcome from an earlier submission.

#### Scenario: An old line declared again
- **WHEN** a later submission's intent names a line whose outcome stands journaled
- **THEN** the submission is refused with `<line> already carries its outcome — a declared line is not redeclared`

#### Scenario: A line born without an outcome
- **WHEN** a line was journaled at the birth and no submission declared it yet
- **THEN** any later submission may declare it

### Requirement: Lines are spelled in one grammar
The machine SHALL read a line reference as `D<n>` or `D<a>..D<b>` ascending, comma-joined in lists, with plain decimal numbers from one up, no sign and no leading zeros.

#### Scenario: Legal spellings
- **WHEN** a field carries `D3`, `D5..D9` or `D1..D4, D9`
- **THEN** the machine reads them as the line numbers 3; 5 to 9; 1 to 4 and 9

#### Scenario: A broken spelling
- **WHEN** a field carries a reference that is not `D` and a number
- **THEN** the machine refuses it with `"<text>" is not a demand line D<n>`

#### Scenario: A descending range
- **WHEN** a field carries `D5..D2`
- **THEN** the machine refuses it with `the range "D5..D2" must ascend`

#### Scenario: A line past the stream
- **WHEN** a field names a line beyond the stream's own count
- **THEN** the machine refuses it with `the range names line D<line> past the stream's <count> lines`

### Requirement: The machine spells line sets with runs collapsed
The machine SHALL spell a set of line numbers back in the same grammar, sorted, with consecutive runs collapsed.

#### Scenario: Three spellings
- **WHEN** the machine spells the numbers 19, 23, 24 and 25
- **THEN** it writes `D19, D23..D25`
- **AND** a lone number is written `D23`, two consecutive numbers `D23, D24`, and a run of three or more `D23..D25`

### Requirement: Unresolved lines are named with their reason
The machine SHALL name every line that carries no outcome as `<line> (no outcome)` and every line whose declared outcome lost or never found its carrier as `<line> (<outcome> pending)`.

#### Scenario: A work line without a requirement
- **WHEN** a line was declared `work` and no standing requirement's lines carry it
- **THEN** the line is named `<line> (work pending)`

#### Scenario: Outcomes that never pend
- **WHEN** a line was declared `answer`, `execute` or `ask`
- **THEN** the line is never named pending — its carrier is a record that only replaces in place

#### Scenario: A carrier removed
- **WHEN** the requirement carrying a `work` line is retired
- **THEN** the line re-opens as pending

### Requirement: The state page accounts the stream
The machine SHALL print on `state.md` how many of the stream's lines a requirement's span or a marker's span claims.

#### Scenario: The accounting line
- **WHEN** the state page renders
- **THEN** it carries `demands: <claimed>/<lines> lines`
