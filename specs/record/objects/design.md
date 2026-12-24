# The Objects — design

## How it is built

### Addressing

An object's address is the hex SHA-256 of its bytes. Its file is the
two-level path the address spells: the first two hex digits name a
directory, the remaining sixty-two name the file inside it. The
address is computed before anything is written, so identical bytes
compute the identical path — dedup is a property of the addressing,
not a step.

### The write

1. The address is computed and the path is looked up. An object that
   already stands is left alone and the address is answered at once.
2. A new object lands atomically — a temporary file in its own shard,
   then a rename — which makes two writers of one object harmless.
3. The written bytes are read back and hashed again. A mismatch is
   `cas: object corrupt`, surfacing a lying disk at write time rather
   than a month later at read time.

### The read

The address is checked for its form — sixty-four lowercase hex digits
— before the path is even built. The bytes are read and hashed; a
mismatch with the address is `cas: object corrupt`; a missing file is
the filesystem's own error. No decompression and no headers: the
objects are kilobyte-sized and stable raw bytes are worth more than
the bytes saved.

A failure names its operation and the address before the system's own
words: `cas put <address>: ` when the landing failed, `cas verify
<address>: ` when the read-back failed or lied, `cas get <address>: `
before `cas: object corrupt`. A missing file is named by the
filesystem alone.

### What is stored, and when

| Bytes | Put at | Read at |
|---|---|---|
| the accepted document's canonical bytes | the landing, before the rotation | never by the machine — the audit's byte truth |
| each listed behavior's canonical bytes, after its merge | the landing, one object a behavior | every fold |
| an execution's standard output beyond 4096 bytes or outside UTF-8 | the execution | never by the machine — the record's address for the audit |

The document's object and the long outputs are write-once records for
the human who reads the journal; the behaviors' objects are load-bearing:
without them the standing cannot fold. The store verifies a write by
its digest; that the bytes read back to the very value is the
writer's law, stated in `submission/document`.

## Implementation map

| Unit | Role |
|---|---|
| `internal/infrastructure/store/cas/cas.go` — `Store`, `New`, `path` | the store over a root and its two-level addressing |
| `internal/infrastructure/store/cas/cas.go` — `Put` | the write: dedup, atomic landing, read-back |
| `internal/infrastructure/store/cas/cas.go` — `Get`, `validAddr`, `ErrCorruptObject` | the verified read and the address's form |
| `internal/application/machine.go` — `accept` | what is put, and in what order |
| `internal/application/machine.go` — `runExecutions` | the long output's object |
| `internal/application/machine.go` — `open` | the store opened over the zone, its `Get` handed to the fold |
