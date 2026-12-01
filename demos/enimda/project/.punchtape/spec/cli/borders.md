# cli/borders — the command-line borders

run: 2

## Story

two fixtures through the CLI, offsets pinned

## Demands

- R3 (lines D3): the CLI prints the four borders of an image

## Claims

- enimda/cli.py:1-18 — 74ebf3363c4a

## Rows

## row 0 — PROOF

command: python3 -m enimda.cli tests/fixed/bordered.jpg
exit: 0
stdout: 7 7 7 7

proof: green (d6dee6ed3c92)

## row 1 — PROOF

command: python3 -m enimda.cli tests/fixed/clear.jpg
exit: 0
stdout: 0 0 0 0

proof: green (9c99f02e5149)

## Verify

- python3 -m enimda.cli tests/fixed/bordered.jpg
- python3 -m enimda.cli tests/fixed/clear.jpg
