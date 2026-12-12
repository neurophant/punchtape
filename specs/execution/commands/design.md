# The Commands — design

## How it is built

### One launcher

There is one way to start a command. It takes an argv, a directory,
an environment and a deadline, and returns what the command left
behind: the exit code, the two captured streams, a flag for the
deadline, and an error when the command never ran to a status the
machine could collect. The build, the executions and the rows all go
through it; only the argv differs — a shell line becomes
`sh -c <line>`, an argv is used as it is.

### The launch

The process is started with the working root as its directory, the
declared environment as its whole environment, both streams captured
in memory, and the standard input left empty. It is made the leader of
its own process group. A failure to start is returned as it is.

### The wait

A goroutine collects the command's status while the machine waits for
one of two things:

- **the status arrives** — a normal exit gives its code; a signal or
  an unusual end gives the code the operating system reports (−1 for
  a death by signal); anything that is not an exit status is a wait
  failure and is returned as an error;
- **the deadline passes** — the group is killed first, then the
  machine waits up to one second for the status goroutine, so the
  captured streams are complete before they are read, and the outcome
  is marked as timed out.

### The group's death

After every wait — normal or not — the group is killed once: a kill
signal to the group's id and to the command itself, then a bounded
poll of at most one second, every ten milliseconds, until the group no
longer answers. A kill signal is not death: a dying member still holds
what it held.

### What becomes a fact

| Outcome | Standing | Facts |
|---|---|---|
| normal exit, expectation holds | green | none |
| normal exit, expectation breaks | red | one per broken expectation |
| exit 127 or "command not found" on stderr | red or green by its expectation | the broken expectations, then the hint |
| deadline passed | red | `timed out after …` |
| failed to launch | red | `launch: <error>`; exit −1 |
| wait failed | red | `launch: wait: <error>`; exit −1 |

A command is judged only for the hint when it ran: a launch failure
and a timeout never carry it.

## Implementation map

| Unit | Role |
|---|---|
| `internal/application/execute.go` — `RunCommand`, `CommandResult` | one command under the whole law |
| `internal/application/execute.go` — `Argv` | a shell line to `sh -c`, an argv as is |
| `internal/application/machine.go` — the row loop of `executeStale` | the row's facts from the outcome, the hint included |
| `internal/infrastructure/process/process.go` — `StartOpts` | the launch: directory, environment, own process group |
| `internal/infrastructure/process/process.go` — `Wait` | the status or the deadline |
| `internal/infrastructure/process/process.go` — `KillGroup` | the group down, the bounded wait |
| `internal/infrastructure/process/process_other.go` — `StartOpts` | the honest refusal where no launch exists: `process port: no implementation on this host` |
| `internal/ports/ports.go` — `Exec`, `Process`, `Outcome`, `LaunchOpts` | the port the launch hides behind |
