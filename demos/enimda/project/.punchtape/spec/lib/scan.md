# lib/scan — the borders on the fixtures

run: 2

## Story

two pictures and one animation scanned in one call, offsets pinned

## Demands

- R2 (lines D2): the borders on the fixtures print

## Claims

- enimda/__init__.py:26-374 — 5fe8d04bb476

## Rows

## row 0 — PROOF

command: python3 -c "from enimda import find_borders; print(find_borders('tests/fixed/bordered.jpg'))"
exit: 0
stdout: Borders(top=7, right=7, bottom=7, left=7)

proof: green (4aee567d88f8)

## row 1 — PROOF

command: python3 -c "from enimda import find_borders; print(find_borders('tests/fixed/clear.jpg'))"
exit: 0
stdout: Borders(top=0, right=0, bottom=0, left=0)

proof: green (e3e048569054)

## row 2 — PROOF

command: python3 -c "from enimda import find_borders; print(find_borders('tests/anima/bordered.gif'))"
exit: 0
stdout: Borders(top=12, right=72, bottom=9, left=80)

proof: green (2106ba77fcff)

## Verify

- python3 -c "from enimda import find_borders; print(find_borders('tests/fixed/bordered.jpg'))"
- python3 -c "from enimda import find_borders; print(find_borders('tests/fixed/clear.jpg'))"
- python3 -c "from enimda import find_borders; print(find_borders('tests/anima/bordered.gif'))"
