# lib/version — the version line

run: 2

## Story

the module reports its version

## Demands

- R1 (lines D1): the version line prints

## Claims

- enimda/__init__.py:1-25 — 82232acfadc6

## Rows

## row 0 — PROOF

command: python3 -c "import enimda; print(enimda.__version__)"
exit: 0
stdout: 3.0.0

proof: green (02fa7ca1725b)

## Verify

- python3 -c "import enimda; print(enimda.__version__)"
