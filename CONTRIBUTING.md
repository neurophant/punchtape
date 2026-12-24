# Contributing

Issues first, pull requests second: open an issue (typos excepted), say
what you want to change and why, and wait for a go before investing in
code.

## Build and check

Building needs Go 1.26+:

```text
make build
```

Everything the repository checks runs through one command:

```text
make venv && make check
```

`make venv` creates the repository-local Python tooling venv from
`uv.lock` (needs [uv](https://docs.astral.sh/uv/)). `make check` then
drives the whole battery: the documentation mirrors' parity gate (every
Russian and Chinese mirror structurally exact against its English
base), ruff and mypy --strict over every Python file of `tools/` and
`campaigns/`, gofmt, go vet, staticcheck, revive, gosec, unparam, gopls
and dupl over every Go file of `cmd/` and `internal/`, misspell over
the machine's own text, the vulnerability scan, the licenses of what
the binary builds on, the SPDX header of every file it belongs to, and
the test suite under the race detector with 100% coverage of non-test
lines under a 120-second ceiling. A change that leaves any of this red
does not go in.

Two helpers write what the battery then checks: `make headers` puts the
SPDX header where it is missing; `make licenses` rewrites
`docs/THIRD_PARTY_LICENSES.md` from the module's dependencies.

## Style

Match the surrounding code: its naming, comment density, and
structure. Repository content is in English; the README and the user
docs come in English, Russian and Chinese — when you change a base
document, change its mirrors in the same act. The parity gate enforces
the structure; the meaning is on you.

Questions and ideas: GitHub Discussions.
