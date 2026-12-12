# The Environment — design

## How it is built

### The clean base

The names of the base are data, not code: the canon's environment
rule lists `PATH` and `HOME`, and the clean environment is built by
reading exactly those names from the launching shell's environment.
Adding a name to the rule would add it to every command.

### The pins

The pin file is read once when the instance opens. Every line is
stripped of a trailing carriage return; blank lines and lines that
begin with `#` pass. Each remaining line is cut at its first `=`, and
four laws are checked in order:

1. **Shape.** The line holds an `=`, and the key matches
   `[A-Za-z_][A-Za-z0-9_]*`. This is what refuses `export`: the word
   becomes part of the key.
2. **Once.** The key was not pinned before. A repeated name is a fork
   the machine refuses to guess on — which line wins depends on the
   child's own reader.
3. **Relative.** The value does not begin with `/`. A pin travels with
   the tree, so nothing in it may point at one machine's disk.
4. **Unquoted.** The value is not wrapped in a matching pair of
   double or single quotes. The value is taken as written; quotes are
   the shell's business, and here there is no shell to strip them.

The first law a line breaks is the one named, with the file, the
line's number, the line itself and the law's own words.

### What a command sees

The command's environment is the clean base followed by the pins
minus the two ceiling pins, in that order. The operating system takes
the last spelling of a name, which is how a pin wins over the base.
The ceiling pins never ride: they name the machine's own limits.

What the machine guarantees is what it hands over. A command spelled
as an argv receives exactly that list. A command spelled as a shell
line receives it through `sh`, and a shell hands its own variables on
too: measured with an empty environment, `/bin/sh` as dash adds
`PWD`, and bash adds `PWD`, `SHLVL` and `_`. Those are the shell's
additions, and the machine neither knows nor removes them.

### The two ceilings

| Pin | Default | Bounds |
|---|---|---|
| `PUNCHTAPE_ROW_TIMEOUT` | 300 s | one command |
| `PUNCHTAPE_RUN_BUDGET` | 3600 s | one run's rows and executions |

A ceiling pin's value must parse as a whole number of seconds greater
than zero. Both ride the environment hash even though no command sees
them: a zone that raises its ceiling asks its rows to prove themselves
again under the new law.

### The environment hash

```
sha256(version ∅ arch ∅ kernel ∅ name1=value1 ∅ name2=value2 …)
```

`∅` is a NUL byte. The arch is the operating system and the
architecture joined by a slash; the kernel is the release line the
kernel reports (empty when it reports nothing); the entries are the
clean base and all the pins, sorted. The hash enters every proof
(`proof`).

## Implementation map

| Unit | Role |
|---|---|
| `internal/application/env.go` — `CleanEnv` | the base: the canon's names, read from the shell |
| `internal/application/env.go` — `ZoneEnv`, `pinKey` | the pin file and its four laws |
| `internal/application/env.go` — `RunEnv` | what a command sees |
| `internal/application/env.go` — `RowTimeoutOf`, `RunBudgetOf`, `pinSeconds`, the pin names and defaults | the two ceilings |
| `internal/application/env.go` — `EnvHash` | the environment's fingerprint |
| `internal/application/kernel_unix.go` — `kernelRelease` | the kernel's release line on Linux |
| `internal/application/kernel_darwin.go` — `kernelRelease` | the kernel's release line on macOS |
| `internal/application/kernel_other.go` — `kernelRelease` | the honest constant where no kernel reports |
| `internal/domain/fprint/fprint.go` — `EnvIdentity`, `EnvHash` | the bytes the hash is taken over |
| `internal/application/canon/canon.yaml` — `env` | the names of the base |
| `internal/application/machine.go` — `open` | where the pins and the ceilings are read, loud on a bad line |
