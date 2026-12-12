# The Behaviors Specification

## Purpose

A behavior is one named unit of visible behavior: what the user gets,
the exact lines of the tree it stands on, the requirements it
answers, and the rows that prove it. Behaviors are how the agent's
claims become measurable — a behavior claims lines, a row runs a real
command, and the expectation pins the bytes the command must leave
behind. This capability is the behavior, its claims, its covers, its
rows and the comparison that turns a row green or red.

## Requirements

### Requirement: A behavior is one named unit
The machine SHALL read a behavior as an id, a name, a prose, its claims, the requirements it covers and its rows.

#### Scenario: The id's alphabet
- **WHEN** a behavior id is not lowercase segments of letters, digits and dashes joined by single slashes
- **THEN** the submission is refused with `behaviors[<i>].id: the id must be [a-z0-9-] segments joined by '/'`

#### Scenario: No id
- **WHEN** a behavior's `id` is empty
- **THEN** the submission is refused with `behaviors[<i>].id: the id is empty`

#### Scenario: An id twice in one submission
- **WHEN** two behaviors of one submission share an id
- **THEN** the submission is refused with `behaviors[<i>].id: the id "<id>" appears twice in one submission`

#### Scenario: No name
- **WHEN** a behavior's `name` is empty
- **THEN** the submission is refused with `behaviors[<i>].name: the name is empty`

#### Scenario: No story
- **WHEN** a behavior's `prose` is blank
- **THEN** the submission is refused with `behaviors[<i>].prose: the prose is empty — tell the behavior's story`

### Requirement: Claims name real lines of the tree
The machine SHALL accept a claim only as a line range `path:first-last`, relative to the working root, whose last line the file really carries.

#### Scenario: A range the tree does not carry
- **WHEN** a claim's file does not stand, or its last line runs past the file's end
- **THEN** the submission is refused with `behaviors[<i>].claims[<j>]: "<text>" is not a line range the tree carries`

### Requirement: One range names one behavior
The machine SHALL refuse a claim that a behavior already holds — one standing in the corpus or one listed earlier in the same submission.

#### Scenario: A claim held by a standing behavior
- **WHEN** a submitted behavior claims a range a standing behavior holds
- **THEN** the submission is refused with `behaviors[<i>].claims[<j>]: the claim "<range>" is already held by <behavior> — one range, one behavior`

#### Scenario: A behavior relisted keeps its claims
- **WHEN** the submission lists the behavior that holds the range
- **THEN** that behavior's own ranges are free for it to claim again

### Requirement: A behavior may stand without claims
The machine SHALL accept a behavior that carries no claims, and SHALL run its rows on every run, their standing always stale.

#### Scenario: Rows that prove nothing about the tree
- **WHEN** a behavior without claims ran its rows green
- **THEN** the state page counts them stale, not green

#### Scenario: A cover from a claimless behavior
- **WHEN** a requirement is covered only by behaviors without claims
- **THEN** the requirement stands uncovered for the verdict

### Requirement: Covers name standing requirements
The machine SHALL refuse a cover that names no requirement standing after this submission's merge.

#### Scenario: A cover of nothing
- **WHEN** a behavior's cover names a requirement that does not stand
- **THEN** the submission is refused with `behaviors[<i>].covers[<j>]: no requirement "<id>" stands after this submission`

### Requirement: Every behavior carries at least one row
The machine SHALL refuse a behavior without rows, for rows are all a behavior proves.

#### Scenario: No rows
- **WHEN** a behavior's `rows` is empty or absent
- **THEN** the submission is refused with `behaviors[<i>].rows: a behavior carries at least one row — rows are all it proves`

### Requirement: A row is one command and its expectation
The machine SHALL read a row as a non-empty `run` and an `expect` naming at least one of `rc`, `out` and `files`.

#### Scenario: An empty command
- **WHEN** a row's `run` is empty
- **THEN** the submission is refused with `behaviors[<i>].rows[<j>].run: the command is empty`

#### Scenario: An empty expectation
- **WHEN** a row's `expect` names nothing
- **THEN** the submission is refused with `behaviors[<i>].rows[<j>].expect: the expect is empty — name rc, out or files`

#### Scenario: Too many expected files
- **WHEN** a row expects more than eight files
- **THEN** the submission is refused with `behaviors[<i>].rows[<j>].expect.files: the row expects <n> files — the ceiling is 8`

#### Scenario: An expected file's path
- **WHEN** an expected file's path is not relative to the working root
- **THEN** the submission is refused at that path's own place

### Requirement: A row pins exact bytes
The machine SHALL count a row as pinned when its `out` is neither empty nor a `contains: ` substring, or when every value of its `files` pins exact bytes.

#### Scenario: What pins and what does not
- **WHEN** a row's expectation is `rc` alone, an empty `out`, or a `contains: ` substring
- **THEN** the row pins nothing

#### Scenario: Files pin together or not at all
- **WHEN** one value of a row's `files` is a `contains: ` substring
- **THEN** the row is not pinned, whatever its other values hold

### Requirement: Every behavior carries a pinned row
The machine SHALL refuse a behavior not one of whose rows pins exact bytes.

#### Scenario: Commentary without bytes
- **WHEN** a behavior's rows all pin nothing
- **THEN** the submission is refused with `behaviors[<i>].rows: no pinned row — rows are commentary without exact bytes; pin the output of one row: out or files with exact bytes ("contains: " prefixes a substring); rc alone pins nothing`

### Requirement: The run is the row's key
The machine SHALL identify a row by the canonical bytes of its command, and SHALL refuse one command that stands twice in a behavior or in two behaviors.

#### Scenario: One command twice in a behavior
- **WHEN** two rows of one behavior carry the same command
- **THEN** the submission is refused with `behaviors[<i>].rows[<j>].run: the run "<command>" appears twice in the rows of "<behavior>" — the run is the row's key`

#### Scenario: One command in two behaviors
- **WHEN** a submitted row's command is already a row of another behavior
- **THEN** the submission is refused with `behaviors[<i>].rows[<j>].run: the run is already the proof of <behavior> — one command proves one behavior`

#### Scenario: Two spellings are two commands
- **WHEN** one row spells `./tool src out` as a shell line and another spells `["./tool", "src", "out"]` as an argv
- **THEN** they are two different runs

### Requirement: The exit code is always measured
The machine SHALL compare a row's exit code against its `rc`, and against zero when `rc` is absent.

#### Scenario: A wrong exit
- **WHEN** a row exits 1 and its expectation names no `rc`
- **THEN** the row is red with the fact `exit: got 1, want 0`

#### Scenario: An expected failure
- **WHEN** a row's `rc` is 1 and the command exits 1
- **THEN** the exit code breaks nothing

### Requirement: Output and files match two ways
The machine SHALL compare `out` against the command's standard output, and each of `files` against a root-relative file read after the run, by exact bytes or by the substring behind the `contains: ` prefix.

#### Scenario: Exact bytes
- **WHEN** a row's `out` is `"hello\n"` and the command prints `hello`
- **THEN** the row's output expectation holds

#### Scenario: A substring
- **WHEN** a row's `out` is `"contains: hello"` and the command prints `well hello there`
- **THEN** the row's output expectation holds

#### Scenario: A file that is not there
- **WHEN** an expected file cannot be read after the run
- **THEN** the row is red with the fact `file <path>: <error>`

#### Scenario: An absent field is not checked
- **WHEN** a row's expectation names no `files`
- **THEN** no file is read

### Requirement: A mismatch is named in the expectation's terms
The machine SHALL spell a broken output or file expectation as `want "<expected>", got "<measured>"`, cutting the measured text at eighty bytes with an ellipsis.

#### Scenario: A wrong output
- **WHEN** a row wants `"hello\n"` and the command prints `hi`
- **THEN** the row is red with the fact `stdout: want "hello\n", got "hi\n"`

### Requirement: A row stands in one of three ways
The machine SHALL give every row the standing green when it ran and every expectation held, red when it ran and something broke or it could not run, and stale when it never ran or its proof moved.

#### Scenario: Green
- **WHEN** a row ran and its expectation left nothing broken
- **THEN** the row stands green

#### Scenario: Red
- **WHEN** a row ran and at least one expectation broke
- **THEN** the row stands red, and the broken facts are journaled as measured

### Requirement: A behavior is bounded
The machine SHALL refuse a behavior carrying more than thirty-two claims or more than sixteen rows.

#### Scenario: Over the claim ceiling
- **WHEN** a behavior carries thirty-three claims
- **THEN** the submission is refused with `behaviors[<i>].claims: the behavior carries 33 claims — the ceiling is 32`

#### Scenario: Over the row ceiling
- **WHEN** a behavior carries seventeen rows
- **THEN** the submission is refused with `behaviors[<i>].rows: the behavior carries 17 rows — the ceiling is 16`
