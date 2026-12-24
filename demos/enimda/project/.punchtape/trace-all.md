# punchtape trace — the whole stream

D1 «The library's version line holds;»
├─ intent: work — «the version line holds»
│  └─ R1 (span D1)
│     └─ lib/version (covers R1)
│        claims: enimda/__init__.py:1-25
│        row 0 PROOF: python3 -c "import enimda; print(enimda.__version__)" → green
D2 «the borders it finds on the fixtures hold.»
├─ intent: work — «the fixture borders hold»
│  └─ R2 (span D2)
│     └─ lib/scan (covers R2)
│        claims: enimda/__init__.py:26-374
│        row 0 PROOF: python3 -c "from enimda import find_borders; print(find_borders('tests/fixed/bordered.jpg'))" → green
│        row 1 PROOF: python3 -c "from enimda import find_borders; print(find_borders('tests/fixed/clear.jpg'))" → green
│        row 2 PROOF: python3 -c "from enimda import find_borders; print(find_borders('tests/anima/bordered.gif'))" → green
D3 «enimda answers from the command line: python3 -m enimda.cli <image> prints the four borders.»
├─ intent: work — «the CLI prints the four borders»
│  └─ R3 (span D3)
│     └─ cli/borders (covers R3)
│        claims: enimda/cli.py:1-18
│        row 0 PROOF: python3 -m enimda.cli tests/fixed/bordered.jpg → green
│        row 1 PROOF: python3 -m enimda.cli tests/fixed/clear.jpg → green
