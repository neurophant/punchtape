# punchtape — the specification tree

This directory is the specification of the machine called punchtape,
as it stands in the code beside it. It was written after the machine,
as a backfill: every statement in it was read from the implementation,
and rows in the machine's own zone measured the tree against the
installed binary. It describes everything the binary does and nothing else.

- **The machine it describes:** punchtape 0.6.1 — `cmd/punchtape` and
  `internal`, 41 production files, 7789 lines.
- **The shape:** the OpenSpec format — one capability, one directory,
  a behavior contract and a design page.
- **The size, measured:** 29 capabilities, 290 requirements, 513
  scenarios; every one of the 265 declared functions and methods of
  the machine is named on a design page.

## What is in a capability

Every directory that holds a `spec.md` is one capability, and it
holds exactly two files.

| File | Answers | Holds |
|---|---|---|
| `spec.md` | what the machine does | `Purpose` in prose, then `Requirements`, each a `SHALL` statement with `Scenario` blocks |
| `design.md` | how the machine does it | the mechanics in prose, the exact bytes and layouts, and the implementation map: every source unit that realizes the capability |

A spec is a behavior contract, not an implementation plan: it names
what someone outside the code can observe — a terminal line, an exit
code, a file's bytes, a record in the journal. The design page is
where the code appears.

Read a spec top down: the `Purpose` says what the capability is and
which neighbors it borrows from; each requirement states one law;
each scenario is one concrete case with its exact outcome.

## The map

The groups follow one task's road through the machine: the launch,
the words, the document, the commands, the accounting, the proof, the
pass, the verdict, the record, the pages — then the law the machine
prints and the human's own check.

| Group | Capability | The question it answers |
|---|---|---|
| Starting | [`call`](call/spec.md) | How is the machine launched, how does it find the zone, and how is a zone born? |
| Starting | [`zone`](zone/spec.md) | Which files stand in `.punchtape`, whose hand writes each, and what is the block in `AGENTS.md`? |
| The words | [`stream`](stream/spec.md) | How are the human's lines numbered, sealed and protected from change? |
| The document | [`submission/document`](submission/document/spec.md) | What is a submission, what does the decoder refuse, and what is the completion act? |
| The document | [`submission/intents`](submission/intents/spec.md) | What can a line of the stream ask for, and what carries the answer? |
| The document | [`submission/registry`](submission/registry/spec.md) | How are requirements, markers, exclusions, orders and notes written and judged? |
| The document | [`submission/behaviors`](submission/behaviors/spec.md) | What is a behavior, a claim, a row, and what makes a row pin bytes? |
| The document | [`submission/merge`](submission/merge/spec.md) | How does a submission join the corpus, and what may it replace? |
| The document | [`submission/validation`](submission/validation/spec.md) | In what order do the rules speak, and what does a refusal do? |
| The commands | [`execution/environment`](execution/environment/spec.md) | What does a command see, and what may a zone pin? |
| The commands | [`execution/commands`](execution/commands/spec.md) | How is one command launched, bounded and ended? |
| The commands | [`execution/order`](execution/order/spec.md) | What runs when — the executions, the build, the rows — and under what budget? |
| The accounting | [`coverage/universe`](coverage/universe/spec.md) | Which files of the tree count, and how are they walked? |
| The accounting | [`coverage/claims`](coverage/claims/spec.md) | What is a claimed line, and when is the tree fully covered? |
| The proof | [`proof`](proof/spec.md) | What is a proof made of, and when must a row run again? |
| The pass | [`run`](run/spec.md) | What are the steps of one run, in their order? |
| The verdict | [`verdict/gates`](verdict/gates/spec.md) | What does it take to record a verdict, and what does the record seal? |
| The verdict | [`verdict/drift`](verdict/drift/spec.md) | How is a moved tree seen under a verdict, named and healed? |
| The verdict | [`verdict/next-instruction`](verdict/next-instruction/spec.md) | How does the machine decide the one thing to do next? |
| The record | [`record/journal`](record/journal/spec.md) | What are the ten record kinds, and how is the present replayed from them? |
| The record | [`record/objects`](record/objects/spec.md) | How are bytes stored by their digest? |
| The pages | [`views/state`](views/state/spec.md) | What stands on `state.md`, line by line? |
| The pages | [`views/report`](views/report/spec.md) | What stands on `report.md`? |
| The pages | [`views/trace`](views/trace/spec.md) | What stands on `trace.md`? |
| The pages | [`views/knowledge`](views/knowledge/spec.md) | What stands on `knowledge.md`? |
| The pages | [`views/corpus`](views/corpus/spec.md) | What are `corpus.yaml` and the spec pages? |
| The pages | [`views/holes`](views/holes/spec.md) | What are `holes.md` and `exclusions-proposal.yaml`? |
| The law it prints | [`canon`](canon/spec.md) | Where does every printed word of law come from? |
| The human's check | [`verify`](verify/spec.md) | What does `punchtape --verify` do, and what does its exit code mean? |

## The eight laws and where they live

The contract prints eight laws, each with an id. This is where each
one is specified.

| Law | What it governs | Specified in |
|---|---|---|
| `law:demand` | the stream, its outcomes, the tree that does not move under quiet intents | `stream`, `submission/intents`, `submission/registry` |
| `law:document` | the one input format, its merge, its bounds | `submission/document`, `submission/merge`, `submission/validation` |
| `law:paths` | every path relative to the working root | `zone` |
| `law:claims` | coverage in line ranges, the universe | `coverage/claims`, `coverage/universe`, `submission/behaviors` |
| `law:proof` | pinned bytes, one run one behavior, staleness | `submission/behaviors`, `proof` |
| `law:candor` | the loud mark, the mandate, the orders, the notes | `submission/registry`, `submission/merge`, `submission/validation` |
| `law:done` | the completion act and the verdict's gates | `verdict/gates`, `verdict/drift`, `submission/document` |
| `law:your-tree` | the environment, the build first, the order of execution | `execution/environment`, `execution/commands`, `execution/order` |

A refusal cites six of the eight. `law:done` and `law:your-tree` state
what the machine itself does, and no field of a document is refused
in their name.

## Conventions

- **Vocabulary.** The tree speaks the machine's own vocabulary —
  zone, stream, demand line, requirement, marker, exclusion, order,
  behavior, claim, row, proof, standing, stale, drift, verdict,
  epoch. Each word means what it means in the machine's contract;
  `docs/GLOSSARY.md` explains every one of them.
- **Exact bytes.** Whatever the machine prints, writes or refuses is
  spelled in backticks exactly as it appears. `<angle brackets>` mark
  a value that changes from run to run.
- **A refusal's law.** A refusal is quoted up to its fact: the machine
  ends every refusal with the law it broke, as `(law:<id>)`, and
  `submission/validation` says which law closes which rule.
- **Places in a document.** `behaviors[2].rows[0].expect` names the
  third behavior's first row's expectation; the machine's refusals
  speak the same way.
- **One requirement, one law.** A requirement states one observable
  law in a sentence with `SHALL`; its scenarios are concrete cases.
- **Requirements are named once.** Inside a spec, a requirement's
  name is unique and under fifty characters — the key a reader and a
  parser can hold onto.

## Constants

Every number the machine stands on, and the spec that states it.

| Constant | Value | In |
|---|---|---|
| machine version | 0.6.1 | `call`, `execution/environment` |
| zone directory | `.punchtape` | `zone` |
| directories the walk skips | `.punchtape`, `.git`, `.hg`, `.svn` | `coverage/universe` |
| base environment | `PATH`, `HOME` | `execution/environment` |
| one document, whole | 524288 bytes | `submission/document` |
| entries per registry list | 64 | `submission/validation` |
| claims per behavior | 32 | `submission/behaviors` |
| rows per behavior | 16 | `submission/behaviors` |
| expected files per row | 8 | `submission/behaviors` |
| row deadline | 300 seconds; `PUNCHTAPE_ROW_TIMEOUT` | `execution/environment` |
| run budget | 3600 seconds; `PUNCHTAPE_RUN_BUDGET` | `execution/environment` |
| an execution's output kept in its record | 4096 bytes | `execution/order` |
| a mismatch's measured text, cut | 80 bytes | `submission/behaviors` |
| a lesson's row, cut | 100 bytes | `views/knowledge` |
| lists capped on the faces | 10 entries | `views/state`, `coverage/claims` |
| digest | SHA-256, 64 hex digits | `record/journal` |
| short digest on the faces | 12 hex digits | `proof` |
| object path | 2 digits, then 62 | `record/objects` |
| epoch file | `epoch-NNNNN.yaml` | `record/journal` |
| row key | `<behavior id>/<row index>` | `proof` |
| wait for a process group's death | at most 1 second | `execution/commands` |
| lock and launch | Linux and macOS | `call`, `execution/commands` |

## What the tree covers

**Inside:** everything the binary does between its launch and its
exit — `cmd/punchtape` and the four layers under `internal`: the
application (the algorithm), the domain (the document, the journal,
the fingerprints, the zone's layout), the infrastructure (the
filesystem, the process, the stores) and the ports between them.

**Outside, and why:**

| What | Why it is not here |
|---|---|
| the test files `internal/**/*_test.go` | they prove the machine to its builders; they are not what the machine does |
| the Russian and Chinese mirrors, the example and the law map of the canon | data the build checks, not run-time behavior; `canon` names them and their part |
| `Makefile`, `tools/`, `scripts/`, `.github/workflows/` | they build, check and ship the machine |
| `get-punchtape.sh`, `install.sh` | they put the machine on a computer |
| `demos/` | four recorded sessions of the machine: examples of behavior, not its definition |
| `campaigns/` | the field research and its data |
| `docs/`, `README*`, `skills/` | the same machine told for readers and agents |

Where this tree and any other document of the repository differ, the
code decides: the tree follows the implementation.

## Six edges of the implementation

Six behaviors are stated in the tree because the machine does them,
measured on the installed binary; the repository's own words say
otherwise or say nothing.

1. **A repeated completion act records a second verdict.** A comment
   in the run's code says an act read again is consumed quietly. The
   machine appends a new `verdict` record, numbered next, with the
   same signature — [`verdict/gates`](verdict/gates/spec.md).
2. **An author may spell a new order's birth size.** The glossary
   calls an order's birth facts the machine's own. A new order that
   arrives with `opened-at-lines` keeps the spelled value, and a
   value below one lets the order close over its own demand line —
   a line that arrived before the order —
   [`submission/registry`](submission/registry/spec.md).
3. **A journal directory without records is an instance.** A zone
   whose `journal` stands empty is not unborn: the machine runs an
   ordinary pass over an empty past and prints an empty `machine at
   birth` — [`call`](call/spec.md).
4. **A shell line sees what the shell adds.** The contract hands a
   command `PATH` and `HOME` plus the pins. A command spelled as a
   shell line also receives the shell's own variables — `PWD` under
   dash — while one spelled as an argv does not —
   [`execution/environment`](execution/environment/spec.md).
5. **An awaiting order has no list on the state page.** The contract
   names the state page the standing and the next step. A deferred
   order is listed with its reason; an awaiting one reaches the human
   through the next instruction alone, which names the first only —
   [`views/state`](views/state/spec.md).
6. **The page and the gate count a covered requirement differently.**
   The state page counts a requirement covered when any behavior's
   `covers` names it; the verdict's gate counts only a behavior with
   claims — [`views/state`](views/state/spec.md),
   [`verdict/gates`](verdict/gates/spec.md).

## The completeness ledger

Two readings, taken from the tree itself. Each capability's design
page names the source units that realize it; the two tables below
are the same reading from the two ends.

### By capability

| Capability | Requirements | Scenarios |
|---|---|---|
| [`call`](call/spec.md) | 13 | 28 |
| [`canon`](canon/spec.md) | 10 | 14 |
| [`coverage/claims`](coverage/claims/spec.md) | 11 | 15 |
| [`coverage/universe`](coverage/universe/spec.md) | 10 | 17 |
| [`execution/commands`](execution/commands/spec.md) | 8 | 14 |
| [`execution/environment`](execution/environment/spec.md) | 7 | 18 |
| [`execution/order`](execution/order/spec.md) | 9 | 18 |
| [`proof`](proof/spec.md) | 10 | 16 |
| [`record/journal`](record/journal/spec.md) | 11 | 17 |
| [`record/objects`](record/objects/spec.md) | 6 | 6 |
| [`run`](run/spec.md) | 11 | 15 |
| [`stream`](stream/spec.md) | 13 | 26 |
| [`submission/behaviors`](submission/behaviors/spec.md) | 15 | 33 |
| [`submission/document`](submission/document/spec.md) | 13 | 24 |
| [`submission/intents`](submission/intents/spec.md) | 12 | 18 |
| [`submission/merge`](submission/merge/spec.md) | 13 | 26 |
| [`submission/registry`](submission/registry/spec.md) | 15 | 36 |
| [`submission/validation`](submission/validation/spec.md) | 12 | 16 |
| [`verdict/drift`](verdict/drift/spec.md) | 7 | 12 |
| [`verdict/gates`](verdict/gates/spec.md) | 11 | 20 |
| [`verdict/next-instruction`](verdict/next-instruction/spec.md) | 8 | 18 |
| [`verify`](verify/spec.md) | 10 | 16 |
| [`views/corpus`](views/corpus/spec.md) | 7 | 10 |
| [`views/holes`](views/holes/spec.md) | 4 | 6 |
| [`views/knowledge`](views/knowledge/spec.md) | 4 | 8 |
| [`views/report`](views/report/spec.md) | 9 | 13 |
| [`views/state`](views/state/spec.md) | 13 | 19 |
| [`views/trace`](views/trace/spec.md) | 7 | 11 |
| [`zone`](zone/spec.md) | 11 | 23 |
| **altogether** | **290** | **513** |

### By source file

Each production file, and the capabilities whose design pages name it.

| Source file | Lines | Specified in |
|---|---|---|
| `cmd/punchtape/main.go` | 70 | `call`, `verify` |
| `internal/application/agentsblock.go` | 149 | `zone` |
| `internal/application/birth.go` | 78 | `call`, `canon`, `stream` |
| `internal/application/canon/canon.go` | 82 | `canon`, `submission/validation` |
| `internal/application/canon/canon.yaml` | 317 | `canon`, `execution/environment` |
| `internal/application/demands.go` | 205 | `stream`, `submission/registry`, `verdict/gates`, `verdict/next-instruction`, `views/state` |
| `internal/application/env.go` | 207 | `canon`, `execution/environment`, `execution/order` |
| `internal/application/execute.go` | 60 | `execution/commands` |
| `internal/application/kernel_darwin.go` | 15 | `execution/environment` |
| `internal/application/kernel_other.go` | 6 | `execution/environment` |
| `internal/application/kernel_unix.go` | 21 | `execution/environment` |
| `internal/application/machine.go` | 1707 | the algorithm's home: named on the design pages of `call`, `coverage`, `execution`, `proof`, `record`, `run`, `stream`, `submission`, `verdict`, `verify`, `views` and `zone` |
| `internal/application/tree.go` | 347 | `coverage/universe`, `zone` |
| `internal/application/verify.go` | 123 | `verify` |
| `internal/application/version.go` | 7 | `call` |
| `internal/application/views.go` | 872 | the pages' home: named on the design pages of `coverage/claims`, `execution/order`, `run`, `submission`, `verdict` and `views` |
| `internal/domain/digest.go` | 14 | `record/journal` |
| `internal/domain/doc/behavior.go` | 31 | `submission/behaviors`, `record/journal` |
| `internal/domain/doc/codec.go` | 175 | `submission/behaviors`, `submission/document` |
| `internal/domain/doc/expect.go` | 77 | `submission/behaviors` |
| `internal/domain/doc/limits.go` | 25 | `submission/document` |
| `internal/domain/doc/lines.go` | 37 | `stream`, `submission/behaviors` |
| `internal/domain/doc/merge.go` | 272 | `submission/merge`, `submission/registry` |
| `internal/domain/doc/model.go` | 183 | `submission/behaviors`, `submission/document`, `submission/intents`, `submission/merge`, `submission/registry` |
| `internal/domain/doc/range.go` | 155 | `stream` |
| `internal/domain/doc/validate.go` | 887 | `submission/behaviors`, `submission/document`, `submission/intents`, `submission/merge`, `submission/registry`, `submission/validation` |
| `internal/domain/fprint/fprint.go` | 61 | `coverage/claims`, `execution/environment`, `proof` |
| `internal/domain/fprint/lines.go` | 270 | `coverage/claims`, `coverage/universe`, `proof`, `views/holes` |
| `internal/domain/journal/codec.go` | 79 | `record/journal` |
| `internal/domain/journal/journal.go` | 441 | `execution/order`, `proof`, `record/journal`, `run`, `stream`, `submission/intents`, `submission/merge`, `submission/registry`, `verdict/drift`, `verdict/gates`, `views/knowledge`, `views/trace` |
| `internal/domain/zone/zone.go` | 73 | `zone` |
| `internal/infrastructure/fsys/flock_other.go` | 11 | `call` |
| `internal/infrastructure/fsys/flock_unix.go` | 26 | `call` |
| `internal/infrastructure/fsys/fsys.go` | 89 | `call`, `zone` |
| `internal/infrastructure/process/process.go` | 101 | `execution/commands` |
| `internal/infrastructure/process/process_other.go` | 19 | `execution/commands` |
| `internal/infrastructure/store/cas/cas.go` | 98 | `record/objects` |
| `internal/infrastructure/store/epochs.go` | 70 | `record/journal` |
| `internal/infrastructure/store/stream.go` | 212 | `record/journal`, `verify` |
| `internal/ports/ports.go` | 81 | `call`, `execution/commands`, `zone` |
| `internal/ports/unwired.go` | 36 | `call` |

For the two files that many capabilities share, the design page of
each capability names the functions it took from the file.

## How this tree was made

The tree was written under the machine it specifies. The repository
owner's working copy carries a zone of the installed machine, kept
out of the repository by the ignore file.

- **The order sits in the machine's stream.** The work was ordered
  through the machine: its zone holds the human's words as the
  stream, and every submission, refusal and verdict of the work is a
  record in its journal.
- **The tree was built on its own branch.** It grew on a branch
  named `specs`, with commits made along the way, and stayed
  unpushed until the owner's own word let it leave. Then the branch
  was merged into `main` as one commit, `main` was pushed, and the
  branch was deleted.
- **The machine measured the tree itself.** The spec and design
  pages of every capability are claimed by a behavior, and every
  behavior carries a row that pins the digest of the pages it claims.
  Beside the seal, most behaviors carry rows that run the installed
  machine in a scratch zone and pin its exact answer — a witness of
  the capability's central scenarios, not a proof of every one of
  them.
- **A fresh clone carries no zone.** The zone is local state: a
  reader of the repository sees the tree, not the journal that
  measured it.

## Keeping the tree true

The tree is true to the code it was read from. When the machine
changes, the spec changes with it, in the same piece of work:

1. Find the capability whose design page names the unit that
   changed.
2. Change its requirements and scenarios to the new behavior, and
   its implementation map to the new units.
3. Read the neighbors the `Purpose` names: a law that moved rarely
   moves alone.

## Where to read more

- `docs/GLOSSARY.md` — the vocabulary, explained.
- `docs/ARCHITECTURE.md` — the machine told as a story for readers.
- `docs/FEATURES.md` — what the machine gives a user.
- `AGENTS.md` — the law of the repository itself.

## About the format

The tree follows OpenSpec's capability format: a directory a
capability, `spec.md` holding `## Purpose` and `## Requirements`,
each `### Requirement:` followed by its `SHALL` statement and its
`#### Scenario:` blocks with `WHEN`, `THEN` and `AND` steps, and the
optional `design.md` beside it for the how. It stands in `specs/` at
the repository root, not in OpenSpec's own `openspec/` directory, and
it carries no change proposals: it is the source of truth alone. The
OpenSpec command-line tool resolves a project by an `openspec/`
directory, so it does not read this tree; a reader and a parser do.
