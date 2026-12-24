# The Run — design

## How it is built

### The steps

| # | Step | What it leaves |
|---|---|---|
| 1 | the chain check | nothing, or the end of the run |
| 2 | the submission slot | an accepted submission, a refusal, or the act riding the run |
| 3 | the executions | `execution-fact` records |
| 4 | the build | a build fact, and the red flag |
| 5 | the claims measured | the first claims map, the environment hash |
| 6 | the stale rows executed | row facts |
| 7 | the tree-lock comparison | a `tree-lock` record when the tree moved |
| 8 | the run record | a `run` record, when facts changed |
| 9 | the verdict step | a `verdict` and a `completion` record, when the act earned them |
| 10 | the report | `report.md`, when something moved |
| 11 | the render | `trace.md` and `trace-all.md`, `knowledge.md` and `knowledge-all.md`, `state.md`, the exclusions proposal, the spec pages |
| 12 | the finish | `corpus.yaml`, the walk cache, the `AGENTS.md` block, the teaching pages, an empty scratch, the terminal line |

Steps two to nine write to the journal; a journal write that fails is
one error line and exit 1. Nothing between two records is a verdict:
the standing moves only after the journal carries the record.

### What changes a fact

Three things make a run fact-changing: a build ran, at least one row
executed, at least one execution landed. A fourth sits in the
submission step: an accepted submission that met no new words signs
its run number on the spot (`stream`). Everything else — the chain
check, a measurement, a render — changes nothing and costs no number.

### The lessons

When the run record is composed, every executed row that stands green
is compared with the fact it replaces. A lesson is recorded when that
fact was red with broken facts and the row's own digest differs — the
row's bytes changed between the red and the green. The lesson carries
the red's first broken fact as its reason, all its broken facts, the
row's canonical bytes before and after (answered by the row-bytes
index the fold and the live accept both build), and two numbers: the
red is named as the run before this one, the green as this run.

### The render and the finish

Every page is composed in memory and compared with the file's bytes;
only a difference is written, atomically. The instruction is computed
once, after the execution, and handed both to the state page and to
the terminal line. The two windowed pages and their ledgers land
before the state page: the state names their bytes as the disk
carries them after this run.

The order of the finish is fixed: the corpus image, the walk cache
(only when the run walked), the `AGENTS.md` block, the three teaching
pages, the removal of the scratch, the terminal line.

## Implementation map

| Unit | Role |
|---|---|
| `internal/application/machine.go` — `run` | the steps in their order |
| `internal/application/machine.go` — `append` | one record to the epoch and to the run's own slice |
| `internal/application/machine.go` — `lessons`, `rowBytesOf` | the lessons of one run |
| `internal/application/machine.go` — `finish`, `clearTmp`, `readFileOrEmpty` | the last steps |
| `internal/application/machine.go` — `nextInstruction` | the one instruction |
| `internal/application/views.go` — `writeIfChanged` | a page written whole, only on a difference |
| `internal/application/windows.go` — `writeTrace`, `writeKnowledge` | the two windowed pages and their ledgers, written before the state page |
| `internal/domain/journal/journal.go` — `Run`, `Lesson`, `RowFact` | the record and the lesson |
| `internal/application/machine.go` — `corpusDoc` | the standing corpus as a document, for the image |
