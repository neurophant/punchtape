# The Canon — design

## How it is built

### The source

One YAML file is embedded into the binary at build time. Its top-level
keys are what the machine reads:

| Key | Held as |
|---|---|
| `contract` | the English contract — the base and the ruler |
| `contract-ru`, `contract-zh` | the mirrors, data for humans |
| `template` | the document template with its teaching comments |
| `reference`, `reference-ru`, `reference-zh` | the reference page and its mirrors |
| `example` | a document that must validate and run green |
| `law-map`, `env` | the rule-to-law parity map; the names of the base environment |

The parse is strict and happens once, guarded by a one-time
initialization; a source that does not parse stops the machine before
it ever runs.

### A unit is a line

The canon's layout law is that the model reads these pages: a unit is
one line — a contract paragraph, law or bullet; a reference entry; a
law-map rule. A block stands behind one blank line. That is why the
contract's lines are long and its paragraphs never wrap.

### What the machine takes at run time

- **The contract's bytes** — printed at a first contact and for an
  unborn zone, written to `contract.md` at the birth and refreshed
  after.
- **The template's and the reference's bytes** — written and
  refreshed the same way.
- **The law ids** — parsed from the contract's lines that begin
  `law:`, the id being the text up to the first space or tab.
- **The environment names** — the base every command sees.

The three written pages are fixed bytes of the binary. These are the
bytes of 0.6.1, by their SHA-256:

| Page | SHA-256 |
|---|---|
| `contract.md` | `76cee8e5b1f1fff5392028ac31264e83d1aa56db0a3fc2e78c2e8929a1a7bdfb` |
| `template.yaml` | `d3b7b2a31ee7346e197cc21144f8ea56c60d0e0b8edcd6987ad167eaa3dc4de3` |
| `reference.md` | `bf697d3dea0d2ee7db968f4e1bea9857b9bfe50cc2117d21f5fb335e10a34b3d` |

The mirrors, the example and the law map are not read at run time.
They are build-time facts: the test battery runs the example against
the real machine and checks the parity map — everything enforced is
printed, everything printed is enforced — so a canon that would lie
about the machine fails the build.

### The contract's shape

```
punchtape — the contract
<the start instruction>
THE CALL, always: …
THE CYCLE: …
law:demand … law:document … law:paths … law:claims … law:proof …
law:candor … law:done … law:your-tree
ZONE FILES. …
YOUR HANDS. <eight duties, one a line>
<the closing sentence: the machine enforces none of these lines>
```

The duties are the one part of the contract the machine does not
turn into a gate. They are addressed to the agent — what a row must
touch, what the stream may carry, whose judgment a mark is, what is
never written, what is never called — and their guard is the human's
eye over the spec pages and the verify call.

## Implementation map

| Unit | Role |
|---|---|
| `internal/application/canon/canon.yaml` | the source |
| `internal/application/canon/canon.go` — `source`, `Load`, `once`, `cached` | the embedded file, parsed once |
| `internal/application/canon/canon.go` — `Source`, `LawRef` | the parsed shape |
| `internal/application/canon/canon.go` — `LawIDs` | the ids read from the contract's headers |
| `internal/application/env.go` — `CleanEnv` | the environment rule in use |
| `internal/application/birth.go` — `birth`, and `machine.go`'s `finish` | the pages written and refreshed |
