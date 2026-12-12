# The Universe Specification

## Purpose

Before anything can be covered, the machine has to know what counts.
The universe is the declared part of the working tree the verdict is
accounted over. This capability is how the machine walks the tree —
one pass that collects every fact it needs — what the walk skips,
how a zone declares a smaller universe, what happens to files outside
it, which files stand outside every count and why, the fingerprint the
walk leaves for the tree lock, and the cache that keeps the walk cheap
without ever becoming a source of truth.

## Requirements

### Requirement: Without a declaration the whole tree counts
The machine SHALL count every file of the working tree when the zone declares no universe, except what the walk always skips.

#### Scenario: No universe file
- **WHEN** `.punchtape/universe` does not stand
- **THEN** every file under the working root is coverage material

### Requirement: The walk skips the tree's own machinery
The machine SHALL skip, wherever they stand, every directory named `.punchtape`, `.git`, `.hg` and `.svn`.

#### Scenario: A zone inside the tree
- **WHEN** a directory of the tree carries its own `.punchtape`
- **THEN** nothing under it is walked, counted or read

#### Scenario: Bookkeeping of version control
- **WHEN** the tree carries `.git`
- **THEN** nothing of it counts

### Requirement: The universe is declared one root a line
The machine SHALL read the universe from `.punchtape/universe` as root-relative paths, one a line, with blank lines and lines beginning with `#` passing.

#### Scenario: One directory declared
- **WHEN** the file holds one line naming a directory of the tree
- **THEN** every file under that directory is coverage material and every other file is outside

#### Scenario: One file declared
- **WHEN** the file holds one line naming a single file
- **THEN** that file alone is coverage material

### Requirement: A malformed declaration refuses the run
The machine SHALL answer a universe line that is not a legal root-relative path with one error line and exit 1, before anything else in the zone is touched.

#### Scenario: An escaping root
- **WHEN** a line of the universe is `/etc` or `../elsewhere`
- **THEN** the machine prints `punchtape: universe refused — .punchtape/universe, line <n>: "<line>" — the law: one root-relative path a line`

### Requirement: A root must carry a file
The machine SHALL refuse a declared root under which the tree carries no file, so an empty universe is never a silent loss of coverage.

#### Scenario: A root that matches nothing
- **WHEN** a declared root names a directory that is empty, or holds only zones and version-control directories, or does not stand
- **THEN** the machine prints `punchtape: universe refused — .punchtape/universe, line <n>: "<root>" — the law: a root carries at least one file of the tree`
- **AND** exits with code 1

### Requirement: Files outside are counted, never judged
The machine SHALL count the files outside the declared roots by name alone, without reading them, and SHALL never let them hold a verdict.

#### Scenario: The rest of the repository
- **WHEN** a zone counts one directory of a large repository
- **THEN** the state page names how many files stand outside
- **AND** no claim and no exclusion is asked of them

### Requirement: Lines are counted from the bytes
The machine SHALL count a file's lines as the spans between its newlines, a last line without a newline counting, and an empty file carrying none.

#### Scenario: Three files, one count
- **WHEN** one file of `n` lines ends with a newline and another does not
- **THEN** both carry `n` lines
- **AND** an empty file carries 0

### Requirement: Some files stand outside every count
The machine SHALL place a file outside the coverage universe wholesale when it holds a NUL byte anywhere, when it is empty, or when it cannot be read — and SHALL name the reason.

#### Scenario: A binary
- **WHEN** a file holds one NUL byte
- **THEN** it stands outside with the reason `a NUL byte`

#### Scenario: An empty file
- **WHEN** a file carries no line
- **THEN** it stands outside with the reason `no lines`

#### Scenario: An unreadable file
- **WHEN** a file of the universe cannot be read
- **THEN** it stands outside with the reason `unreadable bytes`

### Requirement: The walk fingerprints the tree
The machine SHALL compute the tree's own digest as the SHA-256 over the sorted `path`, NUL, `digest`, newline lines of every counted file, each file digested by its whole bytes.

#### Scenario: One moved file
- **WHEN** one counted file changes
- **THEN** the tree's digest changes with it

#### Scenario: A file outside the universe
- **WHEN** a file outside the declared roots changes
- **THEN** the tree's digest does not move

### Requirement: The walk cache accelerates and nothing more
The machine SHALL reuse the line count and the digest of a file whose size and modification time stand as the last walk saw them, and SHALL write the cache once at a run's end, only when the walk moved it.

#### Scenario: An untouched file
- **WHEN** a file's size and modification time equal the cache's record
- **THEN** the walk takes its facts from the cache instead of its bytes

#### Scenario: A deleted cache
- **WHEN** `cache/tree` is removed
- **THEN** the next run recomputes the same numbers

#### Scenario: The proofs never ask the cache
- **WHEN** a behavior's claims are digested
- **THEN** every claimed file is read from the disk directly
