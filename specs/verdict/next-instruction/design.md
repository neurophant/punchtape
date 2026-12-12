# The Next Instruction — design

## How it is built

The instruction is computed once per run, after the execution and
before the render, and handed to two readers: the state page's last
line and the terminal. It is a short decision tree, read top down;
the first branch that answers is the instruction.

| # | Condition | Instruction |
|---|---|---|
| 1 | the run's build ended red | the build's imperative |
| 2 | no behavior, and no requirement, marker, exclusion, order or build either | the first document |
| 3 | no behavior, with registry parts or a build standing | a behavior with a pinned row |
| 4 | a shut verdict gate | that gate's imperative — the first one |
| 5 | a verdict stands on the current corpus version | the standing line with the judgments |
| 6 | otherwise | the act |

Branch four reuses the verdict's own gate list (`verdict/gates`), so
the instruction can never contradict the report: what the report holds
the verdict by, the terminal speaks first. The gates' blockers embed
the zone files' names at the moment they are measured. The nine
gates' imperatives, in the gates' order, are the scenarios of the
requirement that states branch four.

A refusal never reaches the tree: the run ends on its own instruction
right after the refusal's record and pages.

## The judgments

The standing line carries two counts the machine always computes,
zeros included — the agent's judgments made visible where the human
reads: how many of the stream's lines a marker turned away from being
demands, and the whole-percent share of the tree the exclusions hold.
A tree that will not walk is named `the tree unreadable`.

## Implementation map

| Unit | Role |
|---|---|
| `internal/application/machine.go` — `nextInstruction` | the decision tree |
| `internal/application/machine.go` — `judgments` | the two counts |
| `internal/application/machine.go` — `buildRedInstruction` | the build's imperative |
| `internal/application/machine.go` — `verdictBlockers` | branch four's source |
| `internal/application/views.go` — `excludedShare` | the excluded share |
| `internal/application/demands.go` — `markedSet` | the marked words |
