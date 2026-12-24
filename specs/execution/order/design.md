# The Order of Execution — design

## How it is built

### The sequence inside one run

```
submission step  →  executions  →  build  →  fingerprints  →  stale rows
```

Each stage is a plain loop over the commands it owes, every command
launched by the one launcher (`execution/commands`).

### The build

The build command is a field of the corpus: absent in a submission,
the standing one remains; present, it replaces. When the corpus
carries one, every launch runs it, first of all commands. Its fact
has three shapes — a launch failure with the launcher's own words, a
deadline passed, or an exit code — and one flag follows from it: red
when the exit is not zero or the deadline passed. The flag does two
things: it stops the row stage before it starts, and it speaks first
in the verdict's blockers. The submission step ran before it and is
not touched by it.

The build's own wall time is not added to the run's budget.

### The executions

An `execute` intent's command is the machine's answer to a demand
line that asked the machine itself to run something. The executions
of a submission run once, at the submission that carried them, in the
order the intents were declared. There is no proof and no staleness
for an execution: it is a fact, journaled as it happened, and the last
one is what the faces show.

The output is digested always. Up to 4096 bytes of UTF-8 text it rides
in the record; beyond, and for bytes that are not UTF-8, the bytes go
into the object store and the record carries the address — a string
of the journal that is not text never reads back exact. A command that never ran gives the fact the exit
code −1 and no output. A run that executed anything lands a run
record, so the fact's run always names a recorded run.

### The stale rows

Before any row runs, every row of the corpus is compared with its
recorded fact (`proof`). The stale ones form a queue in the corpus's
order: behaviors as the corpus lists them, rows in their places. The
queue is walked once, one command at a time.

### The budget

The run keeps the time its rows and executions have spent. Before
each row the machine asks whether the time spent plus one full row
deadline would overrun the budget — a row is never started on the
hope that it finishes sooner. When the answer is yes, the queue stops
for this run, and one warning names how many rows are left. The rows
keep their staleness and run on the next launch.

## Implementation map

| Unit | Role |
|---|---|
| `internal/application/machine.go` — `run` | the sequence of the stages |
| `internal/application/machine.go` — `runBuild`, `buildFailed`, `buildRedInstruction` | the build, its flag, its instruction |
| `internal/application/machine.go` — `runExecutions` | the executions and their facts |
| `internal/application/machine.go` — `executeStale` | the queue in corpus order, the budget's check, the warning |
| `internal/application/machine.go` — `corpusDoc`, the `Document.Build` merge in `accept` | the standing build command |
| `internal/domain/journal/journal.go` — `Build`, `ExecutionFact`, `Run` | the records' payloads |
| `internal/application/env.go` — `RunBudgetOf`, `RunBudgetPin`, `defaultRunBudget` | the budget's value |
| `internal/application/views.go` — `writeReport` | the build's line |
