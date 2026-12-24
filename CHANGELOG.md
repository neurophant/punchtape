# Changelog

All notable changes to punchtape. One law applies to this history: one
zone, one machine — a zone born on one version is refused by another,
so each entry below also answers "what happens to my zone?".

## [0.7.0] — unreleased

Nine defects repaired, each witnessed on the machine's own binary —
five in the first pass, four the audit of the finished work found
unfinished.

### Fixed

- **An empty journal directory no longer passes for an instance.**
  `.punchtape/journal` present but empty used to let the machine treat
  an existing folder as a born zone; now the machine names the
  directory and refuses: an instance is born by a record, never by a
  directory.
- **An order's birth size is the machine's own fact.** A new order
  that spelled `opened-at-lines` moved its own floor, and a close
  could stand on a line the human never wrote after it. The field is
  refused on a new order, by its name; the size is the stream's as the
  accepted submission leaves it, and the fold keeps what was recorded.
- **The reader stops second-guessing the parser.** A pinned output
  with tab-indented lines was written as a block and then refused by
  the reader's own scan of the bytes. A tab in indentation is the
  parser's refusal alone. The writer quotes every string whose plain
  spelling would not read back exact — several lines, a tab, a
  carriage return, a spelling the format gives another meaning: a
  number, the explicit key's `? `, a key closing with the merge sign
  `<<` — and writes nothing as a block.
- **The wait is visible.** While it works, the machine says each
  command on the error stream, one line as it starts and one as it
  ends, and names a lock it waits for. The standard output stays the
  one terminal line. A row cut by its deadline is journaled with the
  law named: a row's command ends by itself. One price is stated in
  the reference: the error stream is no file of the tree — a pass
  that writes it into the tree moves the tree under answer, execute
  and describe intents.
- **The trace and the knowledge pages are windows.** Both grew with
  every launch — their heads carried the run number, so a page
  nothing moved was rewritten each time — and a long zone carried a
  megabyte and more on two files. Now each page holds the newest
  32000 bytes of its content behind a pointer line, the whole stands
  in `trace-all.md` and `knowledge-all.md`, the state page names the
  four files by their bytes, and a run that moved only its number
  leaves the four files as they stand.
- **An execution's output that is not text no longer kills the
  zone.** The output of an execute intent's command is the one string
  that reaches the journal from outside a document, and bytes that are
  not UTF-8 never read back: every launch after it refused the
  journal. Now the output rides its record only while it is text of at
  most 4096 bytes; anything else goes whole to the object store, the
  record keeping the digest and the address.
- **A birth that never landed is refused with its recipe.** A journal
  of one epoch file with no record was refused as one that carries
  records; a birth record cut mid-write was refused with the codec's
  line and no instruction. Both now answer with their own words and
  one act: remove the journal directory and run again, and the zone is
  born anew. With a later epoch file standing, both are damage by hand
  and keep the damage lines.
- **A command is said on one line.** The progress stream named a
  command as it stood, so a line break inside a word took several
  lines. It is now spelled as it stands while it carries no control
  character and quoted with its escapes otherwise.
- **A refused close names its lines.** The refusal of an order closed
  without a later human line now says which line was the stream's last
  when the order opened and which is the first that closes it.

### Changed

- A multi-line value is written as one quoted line with its escapes,
  never as a block: the canonical bytes of such values — in the
  corpus image, the journal and the proofs — change with it.
- The contract names the two ledgers among the zone's files and says
  that what the machine says while it works goes to the error stream
  and that a row's command ends by itself; the reference teaches the
  two quotes, the windows, the constant, a command said on one line,
  the recipe of a birth that never landed and the two lines of a
  refused close.

### Known issues

- A machine killed while a row's command runs leaves that command and
  its descendants alive, with no owner and no journal record; the
  next launch reaches the same row and runs it again beside the
  survivor. The deadline bounds the row only while the machine lives
  to enforce it.

### Zone compatibility

A zone born on 0.6.1 is refused by 0.7.0 under the version law:
archive it and start fresh.

## [0.6.1] — 2026-12-02

The machine is closed to the agent, and the contract's duties speak
in one voice.

### Added

- **The machine is closed to the agent.** The contract forbids
  reverse-engineering punchtape's binaries, looking for or reading
  anything about it, finding, reading or analyzing its sources,
  wherever it lies: the agent knows punchtape by what it prints, and
  by nothing else. One case alone lifts the ban — the human's work is
  punchtape itself, in punchtape's own repository. The machine
  enforces none of this, and the contract says so. The reason is the
  measurement's own: work judged by a machine the agent has studied
  is not measured.
- The skill carries the same rule in its ground rules.

### Changed

- The contract's duties speak in one voice. Every prohibition on the
  agent stands under `NEVER:`: the agent's words stay out of
  demands.md, the journal is never written, repaired or re-created
  (what looks broken goes to the human as it stands), no unprinted
  line is reported, and the agent never calls `punchtape --verify`
  (the plain call is its run).
- The four demo films are recorded by this machine: the contract's
  duties block, the birth record and the proof hashes carry it.
- The enimda demo stands on the library's release 3.0.0: the source
  slice is pinned to that release's commit, its only two dependencies
  are `numpy` and `Pillow`, and the borders are found in one call on
  two pictures and one animation.

### Zone compatibility

A zone born on 0.6.0 is refused by 0.6.1 under the version law:
archive it and start fresh.

## [0.6.0] — 2026-11-24

The verdict can be re-proved, and the docs say what the machine
does not prevent.

### Added

- **The verify call.** `punchtape --verify` runs the build and every
  row of the standing corpus again without trusting the journal,
  writes nothing, and exits 0 only when every verdict gate stood
  after that run. It is the human's and CI's call; the agent's call
  is unchanged.
- **The agent's duties in the contract.** The contract states what
  honest work is: a row runs the code it claims, the words are the
  human's alone, mark and exclusion are the agent's judgments, the
  journal is the machine's. The machine enforces none of these
  lines, and the contract says so.
- **The standing line names the agent's judgments.** The verdict's
  line counts the words marked not-a-requirement and the share of
  the tree excluded.
- **A demonstration in CI.** `.github/workflows/verify.yml` proves
  the recorded notes demo and refuses a broken copy, on every push;
  the job runs on ubuntu and macos and replays the recorded rjq demo
  twice, requiring the two films byte-identical.

### Changed

- The machine's block in `AGENTS.md` stands as the first lines of the
  file; a block found elsewhere moves there; two blocks are refused.
- The reference states both flags and what the verify call does.
- A lesson is recorded only when the row itself changed; a row that
  stood while the code was fixed leaves no lesson.
- The state page prints a behavior's claims digest once, as
  `digest`; the spec pages and the trace no longer repeat it.
- The rjq demo's refusal pin carries no operating system's error
  number.
- The user docs state the honest limits: the journal can be
  rewritten consistently by an agent that reads the source, and the
  zone is within the agent's reach.

### Zone compatibility

A zone born on 0.5.1 is refused by 0.6.0 under the version law:
archive it and start fresh.

## [0.5.1] — 2026-11-08

The protocol hardened — documents are bounded, the build is part of
the done law — and the zone stands safer under accidents and
concurrency.

### Added

- **Zone lock.** Concurrent calls on one zone serialize on a
  kernel-released `run.lock`; a killed run cannot leave the zone
  frozen — the lock dies with the process that took it.
- **Document ceilings.** A submission document is bounded — its bytes,
  its lists, its behaviors' claims and rows, its expectations' files;
  the constants are printed in the contract. An over-limit submission
  is refused with the ceiling and the place named.
- **Line-range bounds.** A claim that points past the end of the file
  it names is refused at validation, before anything runs.
- **The build in the done law.** `done: true` now requires the declared
  build to stand green; a red build blocks the verdict and the machine
  names it in its one-line instruction.
- **Run budgets for rows.** Command rows carry an explicit run-time
  budget; a hung command cannot hold the zone.
- **The call from below.** The machine finds its zone from any folder
  inside the project — at the root or below it.
- **Continuous integration.** The full battery — vet, staticcheck,
  golint, unparam, gopls, dupl, the 100%-coverage gate, the
  120-second ceiling, ruff and mypy --strict over the Python tools —
  runs on every push and pull request, on ubuntu and macOS.
- **CITATION.cff and CONTRIBUTING.md** — how to cite the work, how to
  help.
- **Repository-local Python tooling** — a uv venv pinned by `uv.lock`
  for the campaign tools: `make venv`, `make python-lint`.
- **Filesystem fault-injection tests** — atomic writes proven under
  injected write failures.

### Changed

- The canon pages state the new laws (bounded documents, the build in
  the done law) in every contract language.
- README carries the demo GIF and the wordmark; the user docs are
  refreshed in all three languages.
- The coverage gate gained an `open` mode — the same diagnosis, no
  failure — for platforms whose kernel leaves branches unreachable;
  the strict reference platform is linux.

### Zone compatibility

A zone born on 0.5.0 is refused by 0.5.1 under the version law:
archive it and start fresh.

## [0.5.0] — 2026-11-01

The first public release. The machine as it stands:

### The protocol

- The human's words enter the work verbatim, one line each, into
  `.punchtape/demands.md`. The machine takes them from the file itself,
  numbers them D1..Dn and seals the past: a touched past line is zone
  damage. (Renamed from the 0.4 wish stream — a paraphrased demand is
  a defect, and the file, not the agent, carries the words.)
- The submission ends with one bare line — `done: true` — and the
  machine decides whether those words may be recorded: it re-runs
  every stale row itself, compares bytes, resolves every word,
  checks the tree against its claims plus loud exclusions. The
  sign-off cannot be said, only earned. (Replaces the 0.4 corpus-copy
  act.)
- The verdict is a journaled, signed fact — sha256 over the canonical
  bytes — that stands as long as the journal does.
- Every line of the tree is either claimed by a check or crossed out
  openly with a reason that cites the words or the law; exclusions
  are data, not shame.
- The machine is one call with no arguments. At birth it prints its
  contract — the whole law on one page; every run answers with one
  line: the next action and the file to touch. The zone carries its
  own manual (contract, template, reference pages), and an `AGENTS.md`
  note points every arriving agent at the state.

### Distribution

- One-line install, no admin rights, no account:
  `curl -fsSL https://github.com/neurophant/punchtape/releases/latest/download/get-punchtape.sh | bash`
- Binaries for linux and darwin, amd64 and arm64, each with a sha256
  sidecar; `make dist` reproduces the set.
- MIT license. The code makes no network calls at all; the machine
  works offline.

## Prehistory: 0.1.0 – 0.4.0

Working iterations of the machine and its protocol — the wish stream,
the corpus-copy sign-off — superseded by 0.5.0. The tags remain for
the record; nothing was publicly released on them.
