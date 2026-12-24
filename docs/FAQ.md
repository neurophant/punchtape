# FAQ — question by question

**English** · [Русский](FAQ.ru.md) · [中文](FAQ.zh.md)

The hard questions, asked out loud and answered with facts. The
discipline of every answer: the truth first, then the mechanism,
then the proof (a link you can open), then what is being done
about it, if anything. "Yes, that is so" is a valid answer here —
honest limits are part of this machine's design, not an
embarrassment to hide.

## Contents

- [How is this different from…?](#how-is-this-different-from)
- [The science](#the-science)
- [The theory](#the-theory)
- [The mechanics](#the-mechanics)
- [Trust and security](#trust-and-security)
- [The product](#the-product)
- [The one-line objections](#the-one-line-objections)
- [About the presentation](#about-the-presentation)

## How is this different from…?

**…from CI or pytest?**
CI judges a push, after the fact, and a human reads the verdict;
it never talks to the agent that wrote the code. punchtape works
inside the task loop: it owns the task's coverage (every line of
the human's words declared, every line of the tree claimed or
crossed out openly), runs the checks itself on every change, feeds
failures to the agent, and seals the finish with a checksum. A
pytest suite is one kind of fuel a check can run — your suite
stays and becomes stronger under the machine.
Proof: [USAGE.md](USAGE.md), the [demos](../demos/) — a verdict
recorded before any push exists.

**…from a harness (Claude Code, Cursor, …)?**
A harness is the agent's execution environment: it runs your
assistant's conversation, and it is one of the parties to the work.
Your agent calls punchtape like any other command, and that does not
make it part of the harness.
punchtape is the external party that owns the task's truth: the
words, the proofs, the verdict. The harness stays exactly what it
is; the arbiter is added beside it.
Proof: the machine never reads your chat and never asks the agent
anything — [ARCHITECTURE.md](ARCHITECTURE.md), "The demand stream".

**…from spec-driven tools like spec-kit?**
Those tools help the agent write and hold a spec inside its own
context; the spec and its checking remain the agent's own word.
Here an external machine takes the human's words verbatim, pins
the checks to lines of code, executes them itself, and seals the
finish — the agent cannot sign its own homework.
Proof: the demand-append record and the chain —
[ARCHITECTURE.md](ARCHITECTURE.md), "The demand stream".

**…from skills, rules, subagents and memory?**
All of them live inside the agent's environment and report back to it.
They change how well the agent works, not where the word "done" comes
from. punchtape is outside that loop. The human's words enter it from
a file, never from the chat. It holds the finish while any line of
them is unresolved. Keep all of it: it composes.
Proof: the words enter the machine from a file, and the finish waits
while any line of them is unresolved — [ARCHITECTURE.md](ARCHITECTURE.md),
"The demand stream" and "The verdict".

**…from guardrails and sandboxes?**
Guardrails constrain what an agent may do; sandboxes constrain
where. Neither measures whether the finished work meets the
owner's words. punchtape does exactly that and nothing else — it
composes with any sandbox you already use.
Proof: the verdict gates — [ARCHITECTURE.md](ARCHITECTURE.md),
"The verdict".

**…from "just write tests"?**
Tests are the fuel — the machine runs them, pins their bytes,
re-runs them when their claimed lines move, and holds the finish
while any line of the task or the tree is unresolved. Writing
tests is what your agent does under the machine; keeping them
honest is what the machine does for you.
Proof: [FEATURES.md](FEATURES.md), the claims and staleness laws.

**…from make/just?**
make runs what you list, once, when you ask; it holds no words,
no coverage, no verdict, no history. punchtape is a state machine:
it knows which checks went stale, which lines of your words are
unresolved, and it will not record done while anything is open.
Proof: the run's staleness arithmetic —
[ARCHITECTURE.md](ARCHITECTURE.md), "The run".

**…from linters?**
Linters check style against fixed rules for everyone. punchtape
checks behavior against your words for this task: the checks are
written for it, pinned to your lines, and re-run on change.

**…from the agent's own self-review?**
Self-review is the agent grading its own homework — the
principal-agent problem in one act. Here the agent may write the
checks, but the machine runs them, pins their bytes, and records
the verdict; a self-declared "done" is one bare line the machine
re-checks.
Proof: the completion act — [ARCHITECTURE.md](ARCHITECTURE.md),
"The verdict".

**…from IDE watch modes?**
A watch mode re-runs a fixed command on file change. It knows
nothing about your words, coverage or a sealed finish, and it runs
inside your editor, not for your agent.

**…from an AI code reviewer (CodeRabbit, Greptile, …)?**
A reviewer reads diffs and leaves comments; the reading is still
yours, and the loop stays open. punchtape runs instead of
commenting: the checks execute in the tree, the failures go back
to the agent as work, and the finish is held until every gate
stands. A comment can be ignored; a held verdict cannot.
Proof: the run and verdict laws — [ARCHITECTURE.md](ARCHITECTURE.md).

## The science

**The paper is a preprint — where is the peer review?**
There is none; it is a preprint, self-published on three preprint
servers with DOIs. Posting there is paid hosting — it buys a slot
and a permanent DOI, never review — and the three servers are
mirrors of one text, not three papers. What stands behind it: the
methodology and the raw campaign data are open in this repository,
and every number cited here traces to a file you can open.
Proof: [RESEARCH.md](RESEARCH.md), [METRICS.md](METRICS.md),
[campaigns/METHODOLOGY.md](../campaigns/METHODOLOGY.md).

**The author evaluated his own tool — conflict of interest?**
Yes, that conflict is real and declared. The design answers it:
acceptance was measured by blind judges against the human's
original words, never by the machine; the raw per-task data is
open for independent recounting.
Proof: the declared
[conflicts of interest](RESEARCH.md#conflicts-of-interest); the
judge role — [METHODOLOGY I.7](../campaigns/METHODOLOGY.md#i7-measurement);
blind export by sealed manifest.

**Who are the "blind judges" — did you hire them?**
No one was hired. A model plays the judge under a frozen prompt:
one micro-judge per cell, the cell's full working tree, judged
against the task's own inputs — never the group label, never the
machine's own verdict. The role scored 1720
points across both groups with 0 missing.
Proof: [METHODOLOGY I.7](../campaigns/METHODOLOGY.md#i7-measurement);
the count — [METRICS.md](METRICS.md).

**n=25 tasks — where are the confidence intervals?**
This is a field evaluation, not a clinical trial. The methodology
does fix the statistics: a two-stage preregistration before the
waves, Clopper–Pearson intervals for shares, bootstrap for
differences, the Holm correction for multiple comparisons. What
is shown here is the measured layer: every task documented per
series (appendices in RESEARCH.md), raw metrics per task in
files. Treat the headline numbers as measured
field results with open data.
Proof: [METHODOLOGY I.7](../campaigns/METHODOLOGY.md#i7-measurement),
Statistics; [RESEARCH.md](RESEARCH.md),
the per-series appendices.

**25 of 25 accepted — circular? The machine decides acceptance, of course it passes.**
Acceptance was not the machine's call. The machine recorded facts;
blind judges compared the results against the original human
words. The machine cannot grade meaning — that was the judges'
work (and remains yours).
Proof: [METHODOLOGY I.7](../campaigns/METHODOLOGY.md#i7-measurement);
the verdict gates measure formal
integrity only — [ARCHITECTURE.md](ARCHITECTURE.md), "The verdict".

**The tasks were chosen by the author — cherry-picking?**
The problem ledger law forbids it: every task that entered, in
every series, stands in the ledger with its input and outcome;
nothing was dropped.
Proof: [METHODOLOGY 0.2f](../campaigns/METHODOLOGY.md#02f-the-problem-ledger-law),
the problem ledger law; the ledger lives
with the raw data.

**No comparison with CI/spec-kit/competitors?**
True — the baseline was the same work without punchtape, not a
head-to-head with other tools. That is the honest boundary of the
claim: the numbers say what changed versus no arbiter, nothing
about rivals.
Proof: [RESEARCH.md](RESEARCH.md), the group design.

**Hawthorne effect — people behave better when watched?**
The isolation law split the groups by campaign — sessions,
permissions, and materials were procedurally identical, and judges
saw anonymized exports. A residual observer effect cannot be ruled
out, and nobody claims otherwise.
Proof: [METHODOLOGY 0.2](../campaigns/METHODOLOGY.md#02-the-campaign-isolation-law)
(isolation), [I.8](../campaigns/METHODOLOGY.md#i8-validity) (validity).

**Costs and tokens were counted by the author himself?**
By the per-task metrics file law: every task carries its own
metrics file — tokens, time, and money per task, open in the raw
data, recountable by anyone.
Proof: [METHODOLOGY 0.2e](../campaigns/METHODOLOGY.md#02e-the-per-task-metrics-file-law);
the raw files under campaigns/.

**The 5–19× economics rides on invented hourly rates?**
The method fixes how hours are accounted (machine's economy,
[METHODOLOGY I.11](../campaigns/METHODOLOGY.md#i11-the-machines-economy))
and reports a range across the field tasks, not
a point. The rate sensitivity is why the range is wide — that is
honesty, not padding.
Proof: [METHODOLOGY I.11](../campaigns/METHODOLOGY.md#i11-the-machines-economy);
[METRICS.md](METRICS.md).

**Was the paper written by an LLM?**
The facts are machine-checkable — films, journals, checksums,
open data; the style of a text proves nothing either way and is
not offered as proof of anything.

**The judges are LLMs — LLM-as-judge is documented to be fragile.**
True, and said in the open: a model plays the judge. The design
assumes that fragility. The judge executes a fixed table row by
row, byte-strict, with no right to edit or adapt. A doubt counts
against the product. A calibration must
pass before any count is recorded, and every table is validated
twice ahead of a wave — a golden product, then one with a broken
feature.
Proof: [RESEARCH.md](RESEARCH.md), "Judges";
[METHODOLOGY I.7](../campaigns/METHODOLOGY.md#i7-measurement).

## The theory

**Goodhart: the agent will game the checks, not the meaning.**
Yes — a check is bytes, and an agent can write a hollow one
(`echo ok`). The design narrows the gap rather than denying it.
Each check is pinned to its claimed lines, with its exact expected
output recorded beside it, and stands on the spec page — the page
of one behavior, where the check is shown beside your words.
Exclusions are loud and cite their reasons. The last look at
meaning stays human.
Proof: the spec pages and the claims law —
[ARCHITECTURE.md](ARCHITECTURE.md); [FEATURES.md](FEATURES.md).

**The oracle problem just moved into YAML?**
The first statement of the words is still human — that oracle is
you, and no tool removes it. What moves out of you is running the
oracle, and that part is cheap, repeatable, byte-exact, and
immutable once written.
Proof: the demand stream and its chain —
[ARCHITECTURE.md](ARCHITECTURE.md).

**Is this verification or validation?**
Verification. The machine checks formal integrity: words resolved,
rows green with pinned bytes, tree equal to claims plus loud
exclusions. Whether that matches your intent — validation — is
the human's last look, said plainly in the README.
Proof: Honest limits in the [README](../README.md).

**"Proof" and "signature" sound grand for checksums.**
They are sha256 sums over canonical bytes — records that
recompute or fail. No cryptography beyond hashing, no identity
claims, and the docs use the words to mean exactly that.
Proof: the chain and digest laws —
[ARCHITECTURE.md](ARCHITECTURE.md).

**The agent writes its own checks — principal-agent unsolved?**
The agent writes each check; the machine runs it, pins it and
gives the verdict; and you see each check beside its claim.
Self-certification is split across sides; nobody claims it is
solved, and faking it is cheap for an agent that reads the source
(see Trust and security).
Proof: the execution and verdict laws —
[ARCHITECTURE.md](ARCHITECTURE.md).

**A sufficiently detailed spec is code — you reinvented programming.**
There is truth in that: full exactness is programming. The machine
never asks the words to be complete. Your lines stay prose; for
each behavior the agent adds one small check — a command and its
exact bytes — and the machine runs it and shows it beside the
words on the spec page. Where prose cannot pin something down, the honest
form is a loud exclusion with a reason, not a pretense of
precision.
Proof: the document law — [ARCHITECTURE.md](ARCHITECTURE.md);
the shape of a real corpus — [demos/tapsum](../demos/tapsum/).

**The agent will meet the spec by rewriting everything — behavior nobody wrote down is lost.**
Yes: words that were never written cannot be protected — no tool
changes that. What the machine does with the gap: every line of
the tree must be claimed by a check or crossed out loudly with a
reason, claimed lines re-earn their pinned bytes after any change,
and a finish that later breaks is marked open with the run that
broke it. The hole is written down, never silent — and the last
look at meaning stays yours.
Proof: the coverage and drift laws —
[ARCHITECTURE.md](ARCHITECTURE.md).

**Agents edit the tests themselves — reward hacking is documented.**
Documented in independent evaluations, and possible here. The
structure makes it loud: a re-spelled check is a new row — the
old row still stands and still pins its bytes. Retiring any check
requires a mandate that names the human line that ordered the
change. Every row's bytes and run numbers are journaled, before
and after, so weakening a guard leaves a written trace.
Proof: the merge and mandate laws —
[ARCHITECTURE.md](ARCHITECTURE.md).

**Why can't the agent just check its own work?**
Because the report and the work come from the same process. This
is measured, not argued. On reasoning benchmarks, models struggle
to correct their own answers when nothing outside answers back, and
sometimes they do worse after the attempt
([Huang et al., 2023](https://arxiv.org/abs/2310.01798)). In one
agent benchmark, across eight model families, false successes made
up 45–48% of the failures in single-control domains: the agent
said the task was done, and the environment said otherwise
([Advani, 2026](https://arxiv.org/abs/2606.09863)). A second
model did not help. In the same study, models acting as judges
could hardly tell a false success from a real one. Their AUROC was
0.65 at best on that benchmark and 0.54 on the other; 0.5 is a
coin toss. Models do have some sense of what they know: larger
models are well calibrated on multiple-choice and true/false
questions when the questions are put the right way
([Kadavath et al., 2022](https://arxiv.org/abs/2207.05221)).
Knowing whether you know an answer is not the same as judging
finished work. The verdict here comes from commands the machine
runs itself.

Something like this happens in people, and medicine has a name for
it: confabulation. Patients state what is false without meaning to
lie and without knowing it. What they say comes out unchecked; the
checking is done by a separate control system in the brain
(Moscovitch, 1989). Checking is a skill of its own, and it
develops with age. Young children who were told to study until they
were sure said they were ready, and usually were not
(Flavell, 1979). A 2026 journal article draws the same parallel for
language models ([de Boer et al., 2026](https://doi.org/10.1038/s44277-026-00064-1)).
Proof: the papers above; the verdict gates —
[ARCHITECTURE.md](ARCHITECTURE.md), "The verdict".

**Is there a psychological theory behind the machine?**
No. The machine was built against false success. You can read it
through psychology, but only up to a point.

Lev Vygotsky's general genetic law of cultural development says
that every higher function appears twice, first between people and
then inside the child, and he names the will among those functions
(Vygotsky, 1996).
punchtape fits that line best: the control of an action first
appears between two parties, and here it stays between two parties
for good, the agent and the machine. Four more authors of Soviet
psychology described the parts of an action. A movement, in Nikolai
Bernstein's account, is built by sensory corrections that come back
along a reflex ring (Bernstein, 1966). For Pyotr Anokhin, the brain
forms a model of the expected result before an act begins, the
acceptor of the result of an action. He also wrote that no model of
artificial intelligence of his day had these properties
(Anokhin, 1998). Petr Galperin split every action into an
orienting, an executive and a control part (Galperin, 1958, quoted
in Liders & Frolov, 2012).
Alexander Luria placed the programming, regulation and control of
activity in the brain's third functional block, the frontal lobes.
In his patients who lost these lobes, a program of action fell
apart: the act followed whatever impression came, or ran on as an
inert stereotype (Luria, 1973). Western neuropsychology came to a
similar picture by another road. Donald Norman and Tim Shallice
proposed a Supervisory Attentional System, tied its functions to
Luria's, and wrote that will corresponds to its output
([Norman & Shallice, 1986](https://doi.org/10.1007/978-1-4757-0629-1_1)).

Where the reading stops: Bernstein's corrections are continuous and
run during the movement, while the machine's checks are discrete and
run after the agent's step. In Anokhin, the acting system forms its
own model of the result. Here it is the same: the agent writes the
expected output of each check, and the machine makes only the
comparison exact. In a person the controlling function is
internalized. Here it stays outside by design: inside the agent it
would be one process reporting on itself again.
Proof: the named sources; the false successes above; Honest
limits in the [README](../README.md).

Open sources:
- Выготский, Л. С. История развития высших психических функций [History of the development of higher mental functions]. Психологическая наука и образование, 1996, 1 (2), 5–8. Источник: [Портал психологических изданий psyjournals.ru](https://psyjournals.ru/journals/pse/archive/1996_n2/Vygotsky)
- Лидерс, А. Г., Фролов, Ю. И. Развитие представлений об ориентировке и ориентировочной деятельности в концепции П. Я. Гальперина [Evolution of concepts of orientation and orienting activity in Galperin's theory]. Культурно-историческая психология, 2012, 8 (4), 13–27. Источник: [Портал психологических изданий psyjournals.ru](https://psyjournals.ru/journals/chp/archive/2012_n4/57734)

## The mechanics

**Agent-written YAML is fragile.**
It is the most common refusal in the field: quotes around values
holding ": " or a comma, tabs refused, a multi-line pin kept one
line. Every refusal names its file, line, and law; a refused
submission stays in the inbox, and no data is lost.
Proof: the document law — [ARCHITECTURE.md](ARCHITECTURE.md);
the field rehearsal numbers — [RESEARCH.md](RESEARCH.md).

**The agent will write garbage checks — everything green.**
It can write a hollow check; the machine cannot read meaning. What
the machine does: pins the check to the lines it claims and puts
it on the spec page beside the human's words — a hollow check is
visible to you at one glance, and its claimed lines are its
responsibility forever.
Proof: the spec pages — [ARCHITECTURE.md](ARCHITECTURE.md).

**This is make plus YAML — reinvented pytest.**
What pytest does not hold: your words as the law of the task,
coverage of the tree by claims or loud exclusions, staleness
arithmetic per claimed line, a sealed verdict with a checksum,
and a film that outlives every session. pytest runs inside this
machine as fuel when you want it.
Proof: the run and verdict laws —
[ARCHITECTURE.md](ARCHITECTURE.md); a live film —
[demos/enimda](../demos/enimda/).

**Arbitrary commands — rm -rf?**
A command sees only `PATH`, `HOME`, and the zone's pinned values;
it runs from the tree root through the shell and dies with its
process group. The machine itself works offline. The owner's
words choose what runs — as they always did.
Proof: the your-tree law — [ARCHITECTURE.md](ARCHITECTURE.md),
[BOOTSTRAP.md](BOOTSTRAP.md).

**The journal got corrupted — is the zone dead?**
The machine quarantines a torn tail to a sidecar and loads the
intact records; damage elsewhere is refused with the file and
record named, and never absorbed silently. With the zone in git,
one checkout restores any green state — verified in the cookbook.
Proof: the torn-tail law — [ARCHITECTURE.md](ARCHITECTURE.md);
recipes with real runs — [USAGE.md](USAGE.md).

**The protocol will change — old films rot?**
A zone born by another machine version is refused — versions
never mix silently. The film is files: archived zones stay
readable as records even when a new zone starts fresh.
Proof: the birth and version laws —
[ARCHITECTURE.md](ARCHITECTURE.md).

**NFS and locks?**
The zone lock is kernel-released flock on local filesystems; on
NFS the safe answer is: keep the zone local.
Proof: the lock law — [ARCHITECTURE.md](ARCHITECTURE.md).

**No Windows?**
Not today — Linux and macOS, amd64 and arm64. Ports are open
work, not a design refusal.
Proof: the [README](../README.md), Requirements.

**One import (yaml) and Go 1.26 — dependencies?**
One external import in the machine, stated with pride; Go 1.26+
only to build from source — the release binary needs nothing but
a unix shell.
Proof: [ARCHITECTURE.md](ARCHITECTURE.md), the package maps.

**Prompt injection through demands or reports?**
The machine never executes prose: words are lines taken verbatim,
documents are data validated by strict decode, and rows run what
their pins say. An injected sentence in a report is text you read
— the machine does not act on it.
Proof: the document and execution laws —
[ARCHITECTURE.md](ARCHITECTURE.md).

**The agent can edit .punchtape/ files directly.**
It can. An edit that breaks the record is loud: the chain recomputes
over the bytes, records re-compose or the zone is damaged — named,
exit 1. An edit that recomputes every fingerprint is not: the
journal holds no secret, and the machine checks that its records
agree with each other, not who wrote them. Trust a verdict, then,
only where it was re-proven, in a place the agent cannot write.
Proof: the chain law — [ARCHITECTURE.md](ARCHITECTURE.md); live
refusal lines — [USAGE.md](USAGE.md).

**Vendor lock-in on the format?**
The zone is plain files — markdown, YAML, sha256-named objects —
readable without the machine, copyable with `cp`, diffable with
git. The film stays readable without this binary.
Proof: the zone's file list — [ARCHITECTURE.md](ARCHITECTURE.md).

**Team workflows — zone in the repo or out of it, conflicts?**
The cookbook walks through both shapes, with real refusal lines:
what to commit (the film) and what stays generated (`cache/`,
`derived/`, `run.lock`), how merges resolve (one side whole, the
journal never merges), how a damaged zone heals (restore the
bytes).
Proof: the team cookbook — [USAGE.md](USAGE.md).

**curl | bash — piping a script into a shell?**
Fair: piping unseen code into a shell is a real risk. The script
is in this repository — read it before running it. It verifies
the release checksums and installs one binary into
`~/.local/bin`, no admin rights. If you want nothing piped:
download the binary and its checksum by hand, or build from
source.
Proof: [get-punchtape.sh](../get-punchtape.sh);
[BOOTSTRAP.md](BOOTSTRAP.md).

**The agent is the machine's operator — the fox guards the henhouse.**
Yes: the operator is the agent, and an agent that controls your
whole screen can fake anything you see. The truth therefore lives
in files the machine owns: the journal recomputes its chain every
run, the views are regenerated from the records, the replays
rebuild films byte-identical, and the zone can sit in git beside
the code. What no design can give you is an agent that cannot lie
— which is why the verdict page is written for your eyes.
Proof: the chain law — [ARCHITECTURE.md](ARCHITECTURE.md); the
replays — [demos](../demos/).

**Is the checker itself an AI — will it hallucinate verdicts?**
There is no model inside the machine. Rows are commands; the
machine runs them and compares bytes; the same inputs give the
same answer on every machine. A flaky command is the task's own
problem — the deadline kills the hang, the fact is recorded red,
and the machine's own answer never varies.
Proof: [FEATURES.md](FEATURES.md), "Deterministic runs";
[ARCHITECTURE.md](ARCHITECTURE.md), "Staleness and execution".

**100% function coverage — a vanity metric?**
It is a floor, and nobody claims more for it. The number
means: every function of the machine executes at least once under
the build's battery — the tests plus the instrumented binary run
on the built-in example task. Two other gates do the real work:
the example must close its verdict through the real machine, and
every enforced rule must be printed by the contract — the same
set, checked both ways.
Proof: the build-time gates — [ARCHITECTURE.md](ARCHITECTURE.md).

**Long tasks rot the context — the state cannot survive them.**
Context is the first thing to rot, true. The state lives outside
every context: the standing, the corpus, the lessons and the next
instruction are files, and the terminal line is one line; the
machine's progress — which command runs, for how long — goes to
the error stream alone. A
session or a model can be swapped mid-task — the next run reads
the zone, not the chat. The demos show work continuing on a
standing verdict across runs.
Proof: the journal and the views —
[ARCHITECTURE.md](ARCHITECTURE.md); [demos/enimda](../demos/enimda/).

## Trust and security

**A hostile agent can sabotage the zone.**
True — an agent with file access can burn the film, and that is the
loud case: the chain and the records recompute, and the damage
shows up named by file. The quiet case is a forger that reads the
source and recomputes every hash: its journal passes as the
machine's own, because the machine verifies consistency, not
authorship. Keep the zone in git and any sabotage can be undone.
Trust a verdict only where it was re-proven — the answers below say how.
Proof: the chain law — [ARCHITECTURE.md](ARCHITECTURE.md); the
proof law — a green row is not run again while its fingerprint
stands.

**Can the film be forged after the fact?**
Yes, by a forger that recomputes every hash consistently. Change
one value without recomputing and the sums stop matching on the
next run. Recompute them all and the journal passes: no key and no
witness lives inside the zone, and the zone is within the agent's
reach.
Proof: the fold and signature laws —
[ARCHITECTURE.md](ARCHITECTURE.md).

**How do I check a verdict the agent handed me?**
Re-prove the zone where the agent cannot write: run
`punchtape --verify`. It runs the build and every row again without
trusting the journal, writes nothing, and answers 0 only when every
verdict gate stood after that run. A forged journal turns red
there. Three moments call for it: before you accept a verdict you
did not watch being earned; when a zone reaches you from elsewhere —
a clone after a handover, a merge of two zones, a restore from a
backup; and in CI, where the same call runs on every push and
before a release. On your own machine the call exposes a forged
journal, but an agent that shares your account can also replace the
tools the rows call — a clean CI machine closes that. The meaning of
the checks stays yours: the commands are the agent's.
Proof: the verify call — [ARCHITECTURE.md](ARCHITECTURE.md); the
recipes — [USAGE.md](USAGE.md).

**How do I see where the agent cut corners?**
Read the film, one page per question. The pages are plain `.md`
files inside `.punchtape/`, the machine's own folder in the project;
the machine writes them itself at the end of every run.

- `trace.md` — each line of the human's words with the agent's
  retelling under it. A reworded line, a line marked not-a-requirement
  with its reason, or a line without a check shows right there. The
  newest lines stand here, the whole stream in `trace-all.md`.
- `state.md` — the verdict line. No line, no recorded finish, whatever
  the agent says. Red checks, the files crossed out whole with their
  reasons, the excluded share of the tree.
- `holes.md` — every range no check claims and nobody crossed out.
- `spec/<name>.md` — each check's command, the output it must print,
  the code lines it claims. A hollow check shows in one glance.
- `report.md` — every failure of the last run, expected against
  actual.

When only part of a file is crossed out, its reason sits in
`corpus.yaml`. No page can show a word that was never written down:
compare `demands.md` with your own prompt. No page can tell a
rewritten journal from a true one: that is `punchtape --verify`.
Proof: the views — [ARCHITECTURE.md](ARCHITECTURE.md), "The render
pass"; a real record — [demos/notes](../demos/notes/).

**A replaced binary could lie about verdicts.**
Yes — trust the binary or build it from source; the release
carries checksums the installer verifies. The films are still
files anyone can check without taking the binary's word.
Proof: the release checksums; [BOOTSTRAP.md](BOOTSTRAP.md).

**Why trust this machine at all?**
Because it asks for the smallest trust available: read the film —
plain files — and re-prove it: `punchtape --verify` on any zone,
or a demo's `replay.sh` from scratch. Everything it claims is bytes
you can check, and what it cannot check it names in the honest
limits.
Proof: [demos/](../demos/) — each with a `replay.sh`; the verify
call — [ARCHITECTURE.md](ARCHITECTURE.md).

## The product

**It's 0.5 — too early to depend on?**
Fair. The protocol is young and versions refuse to mix — that is
the honest cost of a sealed past. What backs early adopters: open
code, open data, films in plain files that outlive the binary.

**How does this make money?**
MIT license, no account, no telemetry — there is no revenue
mechanism in the machine. What comes later is an open question,
answered when there is something to answer with.

**What is the roadmap?**
Windows, team conveniences around the zone, and integrations live
or die by real users' issues — the film decides what matters.

**Bus factor of one?**
True today. What mitigates it is structural: open methodology,
open raw data, plain-file films, MIT — the work survives the author.

**Why a CLI and not a service?**
Because the arbiter must be outside every conversation and
account: one binary beside your project, offline, no server to
trust, no data to leak. A service would be another party — the
thing this machine exists not to be.
Proof: the design law — [ARCHITECTURE.md](ARCHITECTURE.md).

**Integrations with my editor/CI/agent?**
The machine is agnostic by law — any agent that can run a shell
command drives it; CI can re-prove a zone after a push with
`punchtape --verify`, by its exit code. Demos show four stacks;
your harness is the fifth.
Proof: the agnosticity law — AGENTS.md of this repository; the
[demos](../demos/); the recipes — [USAGE.md](USAGE.md).

**The harnesses will build this in — why won't you be absorbed?**
Features get absorbed; that is how software goes. The property
that cannot be absorbed into a harness is the one this machine
exists for: standing outside the conversation. A built-in checker
is the agent grading its own homework again — the
self-certification this project exists to break. An external,
agnostic, offline binary works with every agent, today's and
tomorrow's; if harnesses one day ship sealed external verdicts
over open films, the users have won.
Proof: the design law — [ARCHITECTURE.md](ARCHITECTURE.md),
"What the machine is".

**Who uses this in production?**
This project claims no production users. What stands open today:
three rounds of field tests with raw per-task data, and four demo films
anyone can replay from scratch. This answer will change the day
it stops being true.
Proof: [RESEARCH.md](RESEARCH.md); [demos](../demos/).

**The demos are someone else's code outside your linters.**
Fair read of the Makefile: the demo project slices are excluded
from the lint gates, by one visible line with its reason. The
machine's own code — cmd/, internal/, the tools — runs under the
full battery. The demos carry pinned slices of real projects as
material for the films, each named with its source commit, and
each film is regenerated by its replay.
Proof: the Makefile; each demo's README with its pinned source.

## The one-line objections

**"Models got better — the problem is gone."**
The paper's control group worked with the same-class models and
produced 32 human acceptances per 25 tasks; better code does not
check itself. When it does, retire this tool with our blessing.
Proof: [METRICS.md](METRICS.md).

**"Just check it yourself."**
That is the baseline, measured: 4.4–7.3 hours per 25 tasks. The
machine's group: 0.8–1.3 hours, 25 of 25 first-submission
finishes.
Proof: [METRICS.md](METRICS.md).

**"Token overhead eats the savings."**
Counted in the field: total task cost 5–19× lower with the
machine, tokens included in the per-task metrics files.
Proof: [METHODOLOGY 0.2e](../campaigns/METHODOLOGY.md#02e-the-per-task-metrics-file-law),
[I.11](../campaigns/METHODOLOGY.md#i11-the-machines-economy);
[METRICS.md](METRICS.md).

**"This is TDD from 1999."**
TDD never held the human's words as an immutable chain, never
claimed the tree, never sealed a verdict; this is the loop closed
by an external party — the part 1999 left with the human.
Proof: the chain and verdict laws —
[ARCHITECTURE.md](ARCHITECTURE.md).

**"One more layer of bureaucracy."**
The bureaucracy you have now is you, re-reading diffs. The layer
added here hands that reading to a machine that just does it;
the words you write are the entire interface.
Proof: [METRICS.md](METRICS.md), the verifying-time rows.

**"Offline — can't do cloud?"**
Offline is the feature: the arbiter holds your task's truth
beside your code, where no account, no telemetry, and no network
call can touch it.
Proof: the your-tree law — [ARCHITECTURE.md](ARCHITECTURE.md).

**"The 'machine' style is a cult."**
The voice is chosen and kept consistent so terms mean one thing;
if it reads as ceremony, the glossary maps every word to its plain
file-and-bytes meaning.
Proof: [GLOSSARY.md](GLOSSARY.md).

**"MIT today, patents tomorrow?"**
MIT today. Nothing else is filed or planned; if that ever
changes, the license already granted cannot be taken back.

## About the presentation

**Why does the README read the way it does?**
It is built problem → fix → proof → demos → try it, with every
limit stated on the front page; the depth lives in USAGE. If a
section stops selling or starts preaching, that is a bug — say
so in an issue.

**Why the name and the tape?**
Punched tape: a hole, once punched, cannot be unpunched — the
same property the journal gives every recorded fact.
Proof: the chain law — [ARCHITECTURE.md](ARCHITECTURE.md).

**Why does the glossary read like a law book?**
Because each term names one mechanism with one law; loose
synonyms are how measured things rot. One word, one meaning, one
file.
Proof: [GLOSSARY.md](GLOSSARY.md).
