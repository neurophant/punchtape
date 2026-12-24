# The Call — design

## How it is built

The binary is one entry point. It hands its arguments to a single
launch function, which answers in four ways and in this order:

1. No arguments — the call. The production ports are mounted (the
   operating-system filesystem and process implementations behind the
   machine's two ports), the current directory is read, and the call
   runs over them. A current directory that cannot be read exits 1
   without a word.
2. `--version`, alone — `punchtape <version>` and exit 0. The answer
   comes before any zone is looked for.
3. `--verify`, alone — the verify call (`verify`).
4. Anything else — the argument refusal and exit 1.

The call itself is a short sequence:

- **Find the zone.** Walk upward from the starting directory and stop
  at the first directory that carries an entry named `.punchtape`,
  however the filesystem classes that entry. No such directory up to
  the filesystem root is the first contact: the contract is printed
  from the embedded canon and the launch ends.
- **Lock.** An exclusive advisory lock is taken on the zone's
  `run.lock`, created when absent. A non-blocking probe tells a held
  lock; the call says so on the error stream and blocks until it
  holds the lock; the release is the close of the descriptor, so the
  kernel frees it when a holder dies. The promise holds on local
  filesystems only.
- **Journal or birth.** The journal directory is stat'ed next. When it
  is missing, the contract prints, the stream is read, and the launch
  counts its non-empty lines: none — the no-instance line and exit 0;
  some — the birth.
- **The birth.** One `mkdir` of the journal directory is the birth: an
  "already exists" answer means a parallel launch won, and this one
  continues as an ordinary pass. The winner opens the journal stream,
  appends the `birth` record (the machine's version) and the genesis
  `demand-append` (the count of the stream's non-empty lines and the
  chain value over them), and writes the zone's first files, each
  atomically.
- **Open.** The journal's first record alone is decoded: a birth that
  names another machine version is refused before any other record is
  asked to parse, and a journal of one epoch file that never landed
  its birth record — no record in the file, or the first one cut
  mid-line — is refused with the recipe to remove the directory and
  run again. Then every record loads and folds into the
  standing, the pins and the universe parse, and the lines the machine
  itself holds in `AGENTS.md` are measured.
- **Run.** One pass of the machine (`run`).

## The files the birth writes

| File | First bytes |
|---|---|
| `contract.md`, `template.yaml`, `reference.md` | the canon's pages |
| `corpus.yaml` | the canonical empty document, `{}` |
| `state.md` | `# punchtape state`, `corpus: empty — submit the first document`, `next: .punchtape/inbox.yaml` |
| `report.md` | `# punchtape report`, `no run yet` |
| `knowledge.md` | `# punchtape knowledge`, `no notes yet` |
| `spec/index.md` | `# punchtape spec`, `empty` |

The birth's state page is replaced by the render of the same launch,
which is why a birth run always ends with a full state page.

## Implementation map

| Unit | Role |
|---|---|
| `cmd/punchtape/main.go` — `main`, `launch` | the argument law, the exit code |
| `cmd/punchtape/main.go` — `mounted`, `run`, `verify` | the mount of the production ports and the progress stream, the working directory |
| `internal/ports/unwired.go` | the bindings before the mount: every call panics — `ports: filesystem port not wired` or `ports: process port not wired` — so an unwired port is an assembly error, never a silent default |
| `internal/ports/ports.go` — `FSBind`, `ExecBind` | the two active bindings the mount replaces |
| `internal/application/machine.go` — `Run` | the call's sequence: zone, lock, journal or birth, open, run |
| `internal/application/machine.go` — `lockZone` | the zone's lock and its release |
| `internal/application/machine.go` — `findZone` | the nearest zone carrier upward |
| `internal/application/machine.go` — `slotFrom`, `machine.slot` | a zone file's name as the caller sees it |
| `internal/application/machine.go` — `openBorn`, `open` | the first record's version gate and its refusal of a journal without a birth record — the empty directory, and a journal of one file whose birth record never landed, answered with the recipe to birth anew — the open of a born instance |
| `internal/application/birth.go` — `birth` | the atomic birth and its records |
| `internal/application/version.go` — `Version` | the version the spellings print and the proofs carry |
| `internal/infrastructure/fsys/flock_unix.go` — `Flock` | the lock on Linux and macOS, a held one named on the progress stream before the wait |
| `internal/infrastructure/fsys/flock_other.go` — `Flock` | the lock's honest refusal where the platform carries none: `zone lock: no implementation on this host` |
| `internal/infrastructure/fsys/fsys.go` — `Mkdir` | the one-directory creation whose "exists" answer elects the birth's winner |
