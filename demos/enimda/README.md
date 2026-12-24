# Demo: enimda — new words, new lines, a second verdict

enimda is a real, finished Python library — entropy-based image
border detection
([neurophant/enimda@edf2b3b](https://github.com/neurophant/enimda),
release 3.0.0, running today on Python 3.14). This case shows the
half of punchtape's life that matters most in the long run: **a
feature on top of a standing verdict**. The zone already holds the
library; the human adds one line of new words; the agent writes a
CLI the library never had; only the new lines get claimed, only
the new rows run — and the machine records a second verdict beside
the first. Every terminal line below is real output of
[`replay.sh`](replay.sh); while it works, the machine says each
command on the error stream as it starts and as it ends, and the
terminal keeps its one line.

## Round one — the standing library

The human's words:

```text
The library's version line holds;
the borders it finds on the fixtures hold.
```

The universe counts the package directory; the first document
claims the whole standing module in two behaviors — the version
line, and the border detection pinned on three real fixtures: two
pictures and one animation, each scanned in one call, byte-exact
offsets from real scans. Nothing is red: a backfill checks what
already stands.

```text
punchtape: run 1 — all green — write done: true to .punchtape/inbox.yaml and run to record the verdict
```

```text
punchtape: run 1 — verdict #1 standing — 0 of 2 words marked not-a-requirement, 0 % of the tree excluded — show .punchtape/state.md to the human; new work goes to .punchtape/inbox.yaml as a document
```

## Round two — the human's new words

One line lands in `demands.md`:

```text
enimda answers from the command line: python3 -m enimda.cli <image> prints the four borders.
```

The next run is the whole point of this demo — the machine sees
the words and does nothing with them, because words are not
checks:

```text
punchtape: run 1 — unresolved lines: D3 (no outcome) — submit to .punchtape/inbox.yaml the carrier each declared outcome asks (a requirement on the line, a not-a-requirement marker, or an answer — removing a carrier re-opens its line)
```

The agent writes `enimda/cli.py` — 18 new lines, the library
untouched — and submits the second document: one new behavior
claiming exactly those 18 lines, two rows pinning the CLI's output
on two fixtures. The library's rows do not re-run: their claimed
lines never moved. The report of the run shows only the new work:

```text
# punchtape report — run 2

green: 2
```

The completion act, and the film's last word:

```text
punchtape: run 2 — verdict #2 standing — 0 of 3 words marked not-a-requirement, 0 % of the tree excluded — show .punchtape/state.md to the human; new work goes to .punchtape/inbox.yaml as a document
```

## The film

From [`project/.punchtape/state.md`](project/.punchtape/state.md) —
two signatures, one history:

```text
demands: 3/3 lines; requirements 3 standing, 3 covered; markers: 0
queue: empty
corpus: v2, 3 behaviors
submissions: 2 accepted, 0 refused, 2 completed
machine at birth: 0.7.0
verdict: #2 on v2, run 2, signature bc342643bc6b — standing
verdict history:
- run 1: verdict #1 on v1 recorded — 8741e962076e
- run 2: verdict #2 on v2 recorded — bc342643bc6b
- lib/version: 1 rows — 1 green (claims 1 files / 25 lines; digest 13bcc4f62d6c)
- lib/scan: 3 rows — 3 green (claims 1 files / 349 lines; digest cdb29ffa2a69)
- cli/borders: 2 rows — 2 green (claims 1 files / 18 lines; digest d7d17deb8dd8)
excluded files:
- enimda/__pycache__/__init__.cpython-314.pyc — a NUL byte
- enimda/__pycache__/cli.cpython-314.pyc — a NUL byte
excluded lines: 0 ranges (0 % of tree)
outside the universe: 9 files
universe: 4 of 13 files
```

Below the behaviors stand two honest facts: the machine marked the
`__pycache__` files outside coverage by itself («a NUL byte»), and
the rest of the repo waits outside the universe — 9 files there,
4 counted here.

## Replay it yourself

Needs `punchtape` on PATH (0.7.0) and `python3` (3.12 or newer).
The replay builds its own pinned environment (`.venv`: `numpy`
2.5.5, `Pillow` 13.0.0 — network once), the library's only two
dependencies, and puts it first on PATH, so the machine's clean
rows see exactly these packages.

```bash
./replay.sh
```

On the same machine the film regenerates byte-identical, the walk
cache aside (it carries file mtimes and is gitignored). The border
offsets are integers from entropy comparisons — stable across
runs. The `proof` hashes in the journal and on the spec pages ride
the environment hash: on another machine the same session records
the same greens under different proof hashes. The signature and the
digests in `state.md` are computed from the documents and the
claimed lines alone, so they stay the same.

## Layout

- [`replay.sh`](replay.sh) — the session engine: two rounds, two
  verdicts, nine steps.
- [`scenario/`](scenario/) — both rounds of words, both documents,
  and the feature itself (`feature/enimda/cli.py`) — everything
  the "agent" writes, ready to read.
- [`project/`](project/) — the source slice (pinned to `edf2b3b`),
  its two fixed pictures and one animation, and the film
  (`.punchtape/`).

New to the machine? [`../../README.md`](../../README.md) is the
front page; [`../../docs/BOOTSTRAP.md`](../../docs/BOOTSTRAP.md)
is the one-line start for your own agent. The fresh-project story
is [`../notes/`](../notes/README.md); the standing-repo backfill
is [`../tapsum/`](../tapsum/README.md).
