[![CI](https://github.com/neurophant/punchtape/actions/workflows/ci.yml/badge.svg)](https://github.com/neurophant/punchtape/actions/workflows/ci.yml)
[![release](https://img.shields.io/github/v/release/neurophant/punchtape)](https://github.com/neurophant/punchtape/releases/latest)
[![license](https://img.shields.io/github/license/neurophant/punchtape)](LICENSE)
[![DOI](https://img.shields.io/badge/DOI-10.2139%2Fssrn.7566638-0D1117)](https://doi.org/10.2139/ssrn.7566638)
[![Listed on HeyClaude](https://heyclau.de/badge/skills/punchtape.svg)](https://heyclau.de/entry/skills/punchtape)
[![skills.pub health check](https://skills.pub/api/skills/sickn33-agentic-awesome-skills-punchtape/badge)](https://skills.pub/en/skills/sickn33-agentic-awesome-skills-punchtape)
[![Listed on Spark](https://spark.entire.vc/badges/listed.svg)](https://spark.entire.vc/assets/ag-punchtape?utm_source=github&utm_medium=readme)
[![HOL Guard](https://hol.org/api/registry/badges/plugin?slug=neurophant%2Fpunchtape&metric=release&format=svg)](https://hol.org/registry/plugins/neurophant%2Fpunchtape?utm_source=hol_marketplace&utm_medium=plugins_badge&utm_campaign=plugins&utm_content=neurophant%2Fpunchtape&ref=plugin-author-6f82359e)
[![vskill VERIFIED](https://verified-skill.com/api/v1/skills/neurophant/punchtape/punchtape/badge)](https://verified-skill.com/skills/neurophant/punchtape/punchtape)
[![built with punchtape](https://punchtape.dev/assets/badge.svg)](https://github.com/neurophant/punchtape)
[![Star this repo](https://img.shields.io/badge/If%20it%20helped-Star%20this%20repo-yellow?logo=github)](https://github.com/neurophant/punchtape)

# <img src="docs/img/wordmark.png" width="340" alt="punchtape">
**English** · [Русский](README.ru.md) · [中文](README.zh.md)

**Your AI writes the code. punchtape makes it get the entire job
done — start to finish, with every claim proven.**

punchtape is a small state machine for your computer. Your AI
assistant runs it while working. The machine runs real checks of
the AI's work, tells the AI what to fix, and records the finish
when every check passes. It takes over the loop you know: checking
the agent's work against your words, sending it back, checking
again. And it depends on no agent: it takes nothing on the agent's
word. That is what makes it external. You read the result. You do
not check anything yourself.

Whether you work in an IDE (Cursor, GitHub Copilot) or the
terminal (Claude Code, Codex CLI) doesn't matter. punchtape works
with any agent that has a shell — and doesn't care which frontier
model stands behind it. Your setup stays exactly as it is.
punchtape is not another harness and not a plugin inside the
agent: it stands beside your project as the outside party. It
keeps the whole record of the task and drives the agent through
the work until the job is actually done. In precise terms, it is
an external transactional state machine: the arbiter judges the
work, not the words — and the agent cannot get past its verdicts.

Free. MIT license. Linux and macOS. Works offline. No account.

**[Try it](#try-it)**: three steps, one line to paste.

## The same task, twice

<p align="center"><a href="docs/img/demo-without-punchtape.gif"><img src="docs/img/demo-without-punchtape.gif" width="800" alt="Without punchtape: the agent ships the task, the bug is yours to find"></a></p>

***Without punchtape.** The agent says done. The service answers 500 where the task asked for a 503, so the checking is yours: **two rounds**.*

<br>

---

<p align="center"><a href="docs/img/demo-with-punchtape.gif"><img src="docs/img/demo-with-punchtape.gif" width="800" alt="With punchtape: the same task, the machine makes the agent prove every line, the bug falls out before submission"></a></p>

***With punchtape.** The same task, written once. The machine makes the agent prove every line of the task, so the bug falls out before submission: **one round**.*

## The numbers, measured

Three rounds of field tests (real tasks, one group working with
the machine, one without, independent blind judges), published as
a paper (a preprint, not peer-reviewed; the methodology and the
raw campaign data are open):

> **"Closing the Verification Loop in Generative Development: An
> External Transactional State Machine and a Field Evaluation of Its
> Economics and Convergence"**
> — [SSRN](https://doi.org/10.2139/ssrn.7566638) ·
> [Preprints.org](https://doi.org/10.20944/preprints202610.0325.v1) ·
> [Research Square](https://doi.org/10.21203/rs.3.rs-11271483/v1)

| per 25 tasks | without punchtape | with punchtape |
|---|---|---|
| times you had to verify and accept the work | 32 | 2 |
| your verifying time (est.) | 4.4–7.3 h | 0.8–1.3 h |
| total task cost | 5–19× higher | baseline |
| tasks accepted on first submission | — | 25 of 25 |

Blind judges checked 1720 points across both groups and found
nothing missing in either group. All numbers, series by series:
**[docs/METRICS.md](docs/METRICS.md)**; how the tests were run:
**[docs/RESEARCH.md](docs/RESEARCH.md)**.

## What it is

- **A machine beside your project.** It drives your agent to a
  proven finish and never asks it how the work went. It is also
  where the task's knowledge lives — not inside the
  agent. Your words, what each of them came to mean in the code,
  the checks that prove them, every failure and every fix — all of
  it sits in plain files inside `.punchtape/`, and the machine
  verifies them on every run.
- **One way to read the design comes from psychology.** Lev
  Vygotsky's general genetic law of cultural development says that
  a higher function first appears between two people and only later
  inside one. Here the control of the work appears between two
  parties: the agent and the machine. It stays there for good.
  Where the reading comes from and where it stops:
  [FAQ](docs/FAQ.md#the-theory).

## What it is not

- **Not another harness, plugin or spec framework.** Rules, skills,
  memory, a spec framework: all of it lives inside the agent's
  environment, and the agent is still the one saying it is done.
  Keep it and use both together: it makes the agent write
  better, punchtape makes it finish. This repository's own
  [specs](specs/README.md) were written that way: an agent,
  OpenSpec's format, and punchtape holding the work to its verdict.
- **Not one more thing for the agent to hold in mind.** Context is
  the first thing to rot. Here the task's state is not in the agent
  at all. It sits on disk, and every run hands the agent one line,
  the next step.
- **Not an agent.** It writes no code and splits no work between
  agents.

## Try it

You need two things: your AI assistant and Linux or macOS.
Nothing else. Prefer to look first? The [demos](demos/) below
open without installing anything.

Ready to run? Three steps:

1. Open the folder the work will live in: a new empty one, or
   your existing project.
2. Paste this line to your assistant. It installs the machine and
   sets everything up by itself:

```text
Read https://github.com/neurophant/punchtape/blob/main/docs/BOOTSTRAP.md and act by it.
```

3. Describe what you want in ordinary words. A new task, for
   example:

```text
Make a notes utility: notes add <text> saves a note and prints its number;
notes list prints the notes one per line, oldest first; notes show <number>
prints one note; state lives in notes.json and survives a restart.
```

Or a project that already exists:

```text
Bring this repo under punchtape: read the code, write checks for the behavior that already exists, make them all pass.
```

That's it. The assistant and the machine do the work; you read
the result.

### As a skill

The start from step 2 also ships as a skill,
[skills/punchtape/SKILL.md](skills/punchtape/SKILL.md), listed in the
[agentic-awesome-skills](https://github.com/sickn33/agentic-awesome-skills)
catalog. Install it once, and the skill tells your assistant to step in
whenever a project has a `.punchtape/` folder or you mention punchtape.

```bash
npx skills add neurophant/punchtape
```

The installer is Vercel's `skills` CLI (Node.js 22.20 or later). It
finds the agents on your machine and asks which of them get the skill,
in the current project or, with `-g`, in every project. The CLI
collects anonymous usage data, and `DISABLE_TELEMETRY=1` switches that
off. Or skip the installer and copy the file into your agent's skills
folder by hand.

### Manual installation

**Homebrew** (macOS and Linux):

```bash
brew install neurophant/tap/punchtape
```

**Debian and Ubuntu**. The `.deb` for your architecture sits on the
[releases page](https://github.com/neurophant/punchtape/releases/latest):

```bash
sudo dpkg -i punchtape_0.7.0_amd64.deb
```

**Any unix, with nothing installed**. One command in a terminal:

```bash
curl -fsSL https://github.com/neurophant/punchtape/releases/latest/download/get-punchtape.sh | bash
```

The script downloads one small binary, verifies its checksum, and puts
one command, `punchtape`, into `~/.local/bin`. No admin rights,
no account; once per computer.

Every scenario (a new project, a standing repo, a feature, a bug,
a new model, a handover) is walked in **[docs/USAGE.md](docs/USAGE.md)**,
with a ready prompt for each and the team cookbook.

## See what the agent actually did

The agent's summary is its own word. The record shows both sides:
what the agent claimed and what the machine measured. The first
entry of a real one, from the [notes](demos/notes/) demo:

```
D1 «Make a notes utility: notes add <text> saves a note and prints its number;»
├─ intent: work — «notes add saves a note and prints its number»
│  └─ R1 (span D1)
│     └─ notes/add (covers R1)
│        claims: notes.js:1-19
│        row 0 PROOF: rm -f notes.json && node notes.js add hello && node notes.js add world → green
```

Your words first, then the agent's retelling of them, the code it
claims and the command the machine ran. The whole page is
`trace.md`, one of five. All of them are plain `.md` files inside
`.punchtape/`, the machine's own folder in your project. The machine
writes them itself at the end of every run, the first one included,
so there is nothing for you to create or switch on. Open the folder
in any editor. None of your own yet? Four real ones sit in the
[demos](demos/): open the `.punchtape/` folder of any case. Each
page answers one question:

| Open | It answers |
|---|---|
| `trace.md` | Did the agent keep my words? Each line of the task, its retelling under it, the check beneath that. |
| `state.md` | Is the work finished? The verdict line, red checks, the files crossed out whole and why, how much of the project that is. |
| `holes.md` | What is still uncovered? Every stretch of code no check stands behind and nobody crossed out. |
| `spec/<name>.md` | Is each check as strong as my words? Its command, the output it must print, the code lines it claims. |
| `report.md` | What failed? Every failure of the last run: expected against actual. |

The spec pages double as the project's documentation, always up to
date. No page can show a word that was never written down, so
compare `demands.md` with your prompt.

## The problem it solves

This is what normally happens:

1. You give a task to your AI.
2. The AI answers: "Done! All tested!"
3. The first check against your own words shows otherwise: bugs,
   missing pieces, half of the ask quietly dropped.
4. You send it back. "Done! All tested!" Still not. And again.
   And again.
5. The loop is yours: check, send back, re-check, until the
   result comes close to what you actually asked for.

That is not bad luck. An AI left alone grades its own homework:
it writes, declares success, then moves on. The claim "done"
costs it nothing. The same process writes the code and the
summary, so a check that ran and a check that never ran can end
up in the same sentence. This is measured. In one agent
benchmark, 45–48% of the failures in its single-control domains
looked like this: the agent said the task was complete, and the
environment showed otherwise (a 2026 preprint,
[arXiv:2606.09863](https://arxiv.org/abs/2606.09863)). Proving
the claim has always been your job. punchtape takes that job
away: your words become the law of the task, each claim is
measured by running it, and the work cannot end until it is
genuinely finished.

## The solution

- You write your task in normal words. Your assistant puts your
  words (unchanged, one line each) into `.punchtape/demands.md`;
  the machine takes them from the file itself and verifies the
  recorded words on every run: editing any recorded word stops
  the machine.
- Next to the code, the assistant writes a document describing the
  work: what each line of your task means, which requirements the
  words become, and for each behavior, a check: a real command,
  the exact output it must print, and the exact code lines it
  stands behind.
- The machine runs the checks itself, in your project folder, and
  compares bytes. A check passes or fails. The machine sees the
  real result and never asks the AI.
- A failed check lands in `.punchtape/report.md`: what was
  expected, what actually happened. The assistant reads it, fixes
  the code or the checks. Repeat.
- When everything passes, the assistant sends one line,
  `done: true`, and the machine checks every gate again and records
  the finish with a checksum, in files inside your project.
- Words, checks, results, finishes. All of it is written into
  `.punchtape/`, the zone: the machine's own folder inside your
  project. Nothing is stored in any cloud. Copy the folder. The
  whole history moves with it, byte-identical.

You never learn commands. The AI runs the machine; you write
prompts as always.

## Demos without installing anything

Four recorded cases, each a real run of this version. The full
session record (the whole `.punchtape/` folder) sits in the
repository, and each case's `replay.sh` replays it from scratch
on your machine:

| case | stack | what happens | verdict |
|---|---|---|---|
| [notes](demos/notes/) | Node.js | a new project from zero: a broken build caught red, fixed, every file accounted for, the finish sealed | #1 · af16e90132d4 |
| [tapsum](demos/tapsum/) | Go | an existing repo brought under the machine: 1 of 7 files claimed, the rest openly excluded | #1 · 716b24aa66b6 |
| [enimda](demos/enimda/) | Python | a new feature on finished work: the library untouched, a CLI added, a second finish sealed | #2 · bc342643bc6b |
| [rjq](demos/rjq/) | Rust | a bug caught and fixed: a silent failure pinned down, guarded forever | #1 · 2701cd55c0f8 |

## What you get

- **The work runs start to finish — with proofs.** The machine
  hands the agent its next step, measures each claim by running
  it, and records the finish only when every gate is green,
  sealed with a checksum over exactly what passed.
- **You get your time back.** The machine runs the checks (every
  task, every change), and the table above counts what it hands
  back to you.
- **It works with everything.** Project, language, framework,
  workflow, harness, agent: the machine is agnostic to all of
  it. It sees files, commands and bytes. That is the design: a
  checker that knew your stack would be one more thing to break
  when the stack changes.
- **Nothing from your task gets silently dropped.** Every line of
  your words must be given an outcome, and every line of your
  project must be either covered by a check's claim or crossed
  out openly, with a reason. Otherwise: no finish.
- **The machine remembers, mechanically.** Steps, failures,
  fixes. All of it lands in plain files as pure data, no model
  in between. New session, new AI model, next month. The work
  continues exactly where it stopped. A damaged record of the past
  is rejected and named, and the record is yours. No account, no cloud.
- **Strictly deterministic.** Same task, same code, same
  conditions: the same answer, on your laptop, on the server,
  next year.
- **Nothing for you to operate.** No commands, no config, no
  setup: your words are the whole interface, and the agent runs
  the machine.
- **Edits are cheap.** Change one file → only the checks claiming
  lines of that file run again. Everything that still holds is
  not re-run.
- **If something breaks after the finish, you see it.** The
  machine records which run broke it and which run healed it.

Full list with every detail: **[docs/FEATURES.md](docs/FEATURES.md)**

## Requirements

- Linux and macOS on amd64 or arm64. Windows is not supported yet.
- A unix shell (Linux and macOS have it built in). A command sees
  only `PATH`, `HOME` and the values your project itself sets.
- One binary, one command. No background processes. The machine runs
  only when called, and whatever a command left running dies with
  it. The code contains no network calls at all: no login, no
  account, no telemetry. Your code stays on your machine.
- You need an AI assistant. The machine never writes code
  itself.
- Building from source instead of a release needs Go 1.26+
  (`git clone https://github.com/neurophant/punchtape && cd punchtape && ./install.sh`).

## Honest limits

- The machine compares real output byte by byte; it never reads
  meaning. A recorded finish proves the checks passed exactly as
  written: your words resolved, every check green, the whole tree
  accounted for. It does not prove the code does what you meant:
  anything more would take telepathy. Your words have a surface
  meaning, and you carry another one in your head. Only you can
  check the code against that, so the last look stays yours (the
  spec pages put the claim and the check side by side for exactly
  this).
- The machine never sees your chat. It takes your words from
  `.punchtape/demands.md` and checks the record on every run,
  but it cannot know a word that was never written down.
- The zone is within your agent's reach. The machine checks that
  the journal agrees with itself, not who wrote it. If you did not
  watch a verdict being earned, re-prove it with `punchtape --verify`,
  where the agent cannot write: in CI or on another machine, every
  row runs again.
- The agent's submission is YAML, and YAML has sharp edges:
  quoting rules, no tabs. In the latest field rehearsal this was
  the most common refusal. Each one names its exact place, and
  nothing is lost.
- One zone, one machine: a zone born on another version of
  punchtape is refused. Archive it and start fresh.
- Never edit the files inside `.punchtape/journal/` by hand.
  The machine checks every record and rejects any mismatch.
- Several agents may work one zone: runs take turns
  automatically, one at a time. But the machine does not split
  the work between agents. Who does what is the task owner's
  call. punchtape is an arbiter, not a coordinator.

## If the agent tries to cheat

It can refuse to play. That is your call as the task owner. While
it plays, it cannot declare done. The act is a single line, and the
machine re-checks it. The verdict comes from commands the machine
runs itself. And any hole (an unclaimed line, an unresolved word,
an unpinned check) holds the finish.

And the cheating that tries to hide is the most visible thing of
all. The whole history of the task sits in plain files inside
`.punchtape/`: [See what the agent actually did](#see-what-the-agent-actually-did).

A finish is sealed with a checksum over exactly what passed. The
journal underneath is verified by the machine on every run, and a
damaged record is rejected, not trusted. That check proves the
journal agrees with itself, not who wrote it: an agent that
recomputes every hash can rewrite it consistently. The agent can lie
to your face; it cannot lie to `punchtape --verify`. The call
re-runs the build and every check, writes nothing, and answers by
its exit code, so a forged verdict fails on another machine, in CI
or in a git hook just the same.

## Documentation

- **[docs/BOOTSTRAP.md](docs/BOOTSTRAP.md)**: the one-line start
  for your AI assistant: it bootstraps itself from this page.
- **[docs/USAGE.md](docs/USAGE.md)**: every scenario walked, with
  ready prompts; the team cookbook: the zone in the repo or
  outside it, conflicts and their recipes.
- **[docs/FEATURES.md](docs/FEATURES.md)**: every feature and
  what it gives you.
- **[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)**: how the
  machine works inside, every process in detail, over generated
  code maps.
- **[specs/](specs/README.md)**: the specification tree — every
  behavior of the machine, requirement by requirement. Written
  under punchtape itself, in OpenSpec's format.
- **[docs/METRICS.md](docs/METRICS.md)**: the measured numbers.
  **[docs/RESEARCH.md](docs/RESEARCH.md)**: the study behind
  them.
- **[docs/GLOSSARY.md](docs/GLOSSARY.md)**: every term explained.
- **[docs/FAQ.md](docs/FAQ.md)**: every question, asked and
  answered with links to the facts.
- **[demos/](demos/)**: four recorded sessions on four stacks.
- **[CHANGELOG.md](CHANGELOG.md)**: the history of releases, what
  each version changed.

## FAQ

CI or pytest? A harness? Skills and memory? An agent that cheats?
The [full FAQ](docs/FAQ.md) answers each one, with a link to the fact
behind it.

## Why the name

Punched tape: a nod to the punched card, the paper tape, and
Turing's machine all at once. A hole, once punched, cannot be
unpunched.
Same here: every recorded fact stays as it was. Everything
changes. **The tape remains.**

## Security, conduct and licenses

A vulnerability goes the way [SECURITY.md](SECURITY.md) names — a mail
to the maintainer, not an issue. [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)
says how people treat each other around the project. The code is MIT
([LICENSE](LICENSE)); what it builds on is named with its licenses in
[NOTICE](NOTICE) and [docs/THIRD_PARTY_LICENSES.md](docs/THIRD_PARTY_LICENSES.md).

## Support the project

If punchtape saved you time, consider giving the repository a **Star** on GitHub.

## Badge

If your project runs under punchtape, you can say so in your README:

[![built with punchtape](https://punchtape.dev/assets/badge.svg)](https://github.com/neurophant/punchtape)

Copy this line:

```text
[![built with punchtape](https://punchtape.dev/assets/badge.svg)](https://github.com/neurophant/punchtape)
```

The badge is your statement, not a certificate from us. Put it on only
if there is a `.punchtape/` zone in the repository.
