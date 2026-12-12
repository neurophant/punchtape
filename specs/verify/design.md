# The Verify — design

## How it is built

### The gate before the lock

The call finds the zone as a run does. No zone is one line and exit 1.
A zone without a journal is another line and exit 1 — answered before
the lock is taken, so the lock file is the one thing the check can
leave behind. With a journal, the lock is taken and the instance opens
read-only.

### Read-only means read-only

The stream is opened with a flag that changes one behavior: a torn
last record is refused as damage instead of being quarantined. Nothing
else writes — no record is appended, no page is composed, the slot is
never looked at. The one removal is the scratch, cleared under the
lock at the end, as after a run.

### The re-proof

1. The chain is recomputed; damage ends the call.
2. The build runs, if the corpus declares one. A red build raises the
   same flag a run raises.
3. Unless the build is red, every row of the corpus is executed: under
   the re-proof every row is stale by definition. The queue, the
   corpus order, the budget's check and the deadline are the run's
   own. The facts this execution produces replace the journal's in
   memory alone.
4. The verdict's gates are asked once — the same function a run asks,
   the drift included — over the freshly measured claims and the
   facts of this execution.

### The answer

The terminal carries, in order: a line for each executed row that
ended red, with its key and its broken facts; a line for each shut
gate's note; a line for each warning. Then the last line. The call is
proven only when the corpus is not empty, no gate is shut, no row ran
red and no warning was raised; the exit code follows the last line.

The judgments on the last line are the same two counts a run prints
with a standing verdict — the marked words and the excluded share —
so the human reads the agent's judgments at the one moment the agent
had no hand in.

## Implementation map

| Unit | Role |
|---|---|
| `internal/application/verify.go` — `Verify` | the gate before the lock, the lock, the read-only open, the scratch |
| `internal/application/verify.go` — `reprove` | the re-proof and the answer |
| `internal/application/machine.go` — `executeStale` under `verify`, `verdictBlockers`, `judgments` | the pieces a run shares |
| `internal/infrastructure/store/stream.go` — `Stream.ReadOnly`, `loadFile` | the torn tail refused |
| `cmd/punchtape/main.go` — `launch`, `verify` | the spelling and the exit code |
