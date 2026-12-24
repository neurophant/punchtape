# The Objects Specification

## Purpose

Some bytes must outlive the page they appear on: every accepted
document, every behavior as it stood after a merge, the long output of
an execution. They live in the zone's object store, content-addressed
— an object's name is the digest of its bytes, so the same bytes are
stored once and can never silently differ from their name. This
capability is the store's addressing, its writing and reading
discipline, and what the machine puts into it.

## Requirements

### Requirement: An object is named by its bytes
The machine SHALL store an object under the SHA-256 of its bytes in hex, as the file `<first two hex digits>/<the remaining sixty-two>` under `.punchtape/journal/objects`.

#### Scenario: The address of a document
- **WHEN** a document is accepted
- **THEN** its canonical bytes are stored, and their digest is the address the submission record carries

### Requirement: Identical bytes are stored once
The machine SHALL leave an object that already stands untouched and answer the same address.

#### Scenario: A document submitted twice
- **WHEN** two accepted submissions carry identical canonical bytes
- **THEN** one object stands, and both records name it

### Requirement: Every write is verified
The machine SHALL read an object back after writing it and SHALL refuse it when the bytes read do not hash to the address.

#### Scenario: A lying disk
- **WHEN** the bytes read back differ from the bytes written
- **THEN** the write fails with `cas: object corrupt`

### Requirement: Every read is verified
The machine SHALL refuse an object whose bytes do not hash to its address when it is read.

#### Scenario: A damaged object
- **WHEN** an object's file is altered by hand
- **THEN** the read fails with `cas: object corrupt`
- **AND** the fold fails and the call does not happen

### Requirement: An address has one form
The machine SHALL read only an address of exactly sixty-four lowercase hex digits.

#### Scenario: A malformed address
- **WHEN** an address is shorter, or holds a character outside the lowercase hex digits
- **THEN** the read fails with `cas: bad address "<text>": want 64 hex digits` or `cas: bad address "<text>": want lowercase hex`

### Requirement: The store holds three kinds of bytes
The machine SHALL put into the store an accepted document's canonical bytes, each listed behavior's canonical bytes as it stands after the merge, and an execution's output beyond 4096 bytes or outside UTF-8.

#### Scenario: What never enters
- **WHEN** a submission is refused
- **THEN** nothing of it is stored
