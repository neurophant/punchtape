# The Universe — design

## How it is built

### The declaration

The universe file is read when the instance opens. Every line is
stripped of a trailing carriage return; blank and comment lines pass.
Each remaining line must satisfy the path law (`zone`) and is kept
with its line number. Then every root is proven to carry at least one
file the tree counts: a root that is a file carries itself; a
directory is descended until the first file is met, stepping over the
zone and the version-control directories. A root that carries nothing
is refused by its own place in the file.

### The walk

One pass over the working root collects every fact the machine counts:

- a directory named `.punchtape`, `.git`, `.hg` or `.svn` is skipped
  whole, wherever it stands;
- a file outside every declared root is counted by name alone and
  never opened;
- a file inside is counted, then either taken from the walk cache —
  when its size and its modification time in nanoseconds equal the
  cached record — or read:
  - unreadable → outside the universe, `unreadable bytes`;
  - a NUL byte anywhere → outside the universe, `a NUL byte`;
  - no lines → outside the universe, `no lines`;
  - otherwise → a line count and a digest of the whole bytes, and a
    new cache record.

The files are sorted by path at the end of the pass.

### Line counting

A file's lines are the spans between its newlines. The count is one
plus the number of newlines, minus one when the file ends with a
newline; an empty file carries none.

### The tree's digest

Every counted file — those outside the coverage universe included —
contributes one line to the digest: its path, a NUL, the digest of
its whole bytes (or the word `unreadable`), a newline. The lines are
sorted by path and hashed. The digest is what the tree lock measures
before and after a locked submission (`submission/intents`), which is
why a file outside the declared universe cannot trip the lock: it is
never inside the digest.

### The walk cache

`cache/tree` holds one record a line — path, size, modification time,
line count, digest, separated by tabs — sorted by path. A line that
does not parse is a miss for its path. The walk replaces its in-memory
copy with what it saw: vanished files leave, fresh reads land, hits
stand. At the end of a run that walked, the bytes are written only if
they differ from the file's. The cache is never consulted for claims:
a claimed range's digest always comes from the file's bytes.

## Implementation map

| Unit | Role |
|---|---|
| `internal/application/tree.go` — `readUniverse` | the declaration and its law |
| `internal/application/tree.go` — `carriesFiles`, `under` | a root proven to carry a file; a path's membership |
| `internal/application/tree.go` — `newTreeScope`, `loadCache`, `cacheBytes` | the scope of one run: the roots and the cache |
| `internal/application/tree.go` — `walk`, `treeFacts`, `treeEntry`, `vcsMetadataDirs` | the one pass |
| `internal/application/tree.go` — `FileLines` | a file's line count, read directly |
| `internal/application/machine.go` — `open`, `finish` | where the scope opens; where the cache is written |
| `internal/domain/fprint/lines.go` — `CountLines`, `TreeDigest`, `FileDigest`, `UnreadableDigest`, `FileLineCount` | the line count and the tree's digest |
