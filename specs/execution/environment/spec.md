# The Environment Specification

## Purpose

Every command the machine runs — the build, an execution, a row —
sees one declared environment and nothing else. This capability is
that environment: the two names taken from the shell that launched
the machine, the zone's pins that join them, the law a pin must
obey, the two pins that are ceilings rather than variables, and the
fingerprint the environment leaves inside every proof.

## Requirements

### Requirement: A command sees a declared environment alone
The machine SHALL hand every command exactly `PATH` and `HOME`, taken from the shell that runs the machine, plus the zone's pins — and nothing of what it inherited.

#### Scenario: Nothing inherited
- **WHEN** the shell that runs the machine exports other variables
- **THEN** the machine hands none of them on

#### Scenario: A pinned name
- **WHEN** the zone pins `TOOLS=tools/bin`
- **THEN** every command is handed `TOOLS` with that value

#### Scenario: A command spelled as an argv
- **WHEN** a command is an argv list
- **THEN** its environment is exactly the declared set

#### Scenario: What a shell adds is the shell's
- **WHEN** a command is a shell line
- **THEN** it runs through `sh`, which hands the declared set on and may add variables of its own — `PWD` under a shell that sets it
- **AND** the machine neither adds nor removes any of them

### Requirement: Pins are declared in one file
The machine SHALL read the zone's pins from `.punchtape/env`, one `KEY=VALUE` a line, the key matching `[A-Za-z_][A-Za-z0-9_]*`, the value being the rest of the line after the first `=` exactly as written.

#### Scenario: What passes
- **WHEN** the file holds blank lines, comment lines beginning with `#`, or lines ending in a carriage return
- **THEN** they pass: blank and comment lines carry nothing, the carriage return is tolerated

#### Scenario: An empty value
- **WHEN** a line spells a key, the `=` and nothing after it
- **THEN** the pin carries the key with an empty value

### Requirement: A pin wins on its name
The machine SHALL let a pin's value replace the value of a clean name when both spell the same name.

#### Scenario: A pinned PATH
- **WHEN** the zone pins `PATH`
- **THEN** the commands see the pinned `PATH`, not the shell's

### Requirement: A malformed pin refuses the run
The machine SHALL answer a pin line of the wrong shape with one error line naming the file, the line and the law, and exit 1, before anything else in the zone is touched.

#### Scenario: A line that is not a pin
- **WHEN** a line holds no `=`, or its key does not match the alphabet — `export KEY=value` among them
- **THEN** the machine prints `punchtape: env pin refused — .punchtape/env, line <n>: "<line>" — the law: one KEY=VALUE a line, the key [A-Za-z_][A-Za-z0-9_]*, no export, no quotes, no absolute paths; rows run from the tree root with the PATH and HOME of the shell that runs the machine plus these pins`

#### Scenario: A name pinned twice
- **WHEN** two lines name one key
- **THEN** the machine prints `punchtape: env pin refused — .punchtape/env, line <n>: "<line>" — the law: a name pins once; two lines name <KEY>, take one out`

#### Scenario: An absolute path
- **WHEN** a value begins with `/`
- **THEN** the machine prints `punchtape: env pin refused — .punchtape/env, line <n>: "<line>" — the law: no absolute paths; a pin travels with the tree, so its paths are relative to the tree root`

#### Scenario: A quoted value
- **WHEN** a value is wrapped in a pair of double or single quotes
- **THEN** the machine prints `punchtape: env pin refused — .punchtape/env, line <n>: "<line>" — the law: no quotes; the value is the line after the first =, taken as written`

### Requirement: The row deadline is a ceiling the machine holds
The machine SHALL read `PUNCHTAPE_ROW_TIMEOUT` as the deadline of every command it runs, in whole seconds, and SHALL never pass it to the commands themselves.

#### Scenario: The standing deadline
- **WHEN** the zone pins no deadline
- **THEN** every command runs under a deadline of 300 seconds

#### Scenario: A raised deadline
- **WHEN** the zone pins `PUNCHTAPE_ROW_TIMEOUT=900`
- **THEN** every command runs under a deadline of 900 seconds
- **AND** no command's environment carries the name

#### Scenario: A deadline that is not whole seconds
- **WHEN** the pin spells zero, a negative number, a fraction or a word
- **THEN** the machine prints `punchtape: env pin refused — .punchtape/env: "PUNCHTAPE_ROW_TIMEOUT=<value>" — the law: the row deadline pin names whole seconds, a positive number`
- **AND** exits with code 1

### Requirement: The run budget is a ceiling the machine holds
The machine SHALL read `PUNCHTAPE_RUN_BUDGET` as the budget of one run's own commands, in whole seconds, under the same law as the deadline pin, and SHALL never pass it to the commands.

#### Scenario: The standing budget
- **WHEN** the zone pins no budget
- **THEN** one run may spend 3600 seconds on its commands

#### Scenario: A budget that is not whole seconds
- **WHEN** the pin spells anything but a positive whole number of seconds
- **THEN** the machine prints `punchtape: env pin refused — .punchtape/env: "PUNCHTAPE_RUN_BUDGET=<value>" — the law: the run budget pin names whole seconds, a positive number`
- **AND** exits with code 1

### Requirement: The environment is fingerprinted
The machine SHALL compute one environment hash over the machine's version, its operating system and architecture, the kernel's release, and the sorted set of every name and value actually passed to the commands, the two ceiling pins included.

#### Scenario: The hash inside every proof
- **WHEN** any of these moves — the machine itself, the host, a pin, the `PATH` or the `HOME`
- **THEN** every proof moves with it
- **AND** the rows stand stale until they run again under the new environment

#### Scenario: A ceiling pin rides the hash
- **WHEN** the zone raises the row deadline
- **THEN** the proofs move, though the commands never saw the pin
