# The Commands Specification

## Purpose

The machine runs real commands and believes only what they leave
behind. This capability is how one command is run: from where, under
which spelling, in what environment, for how long, and what happens
to whatever it starts. The same law carries the build, an execution
and a row — the machine has one way to launch a command, and a
command cannot escape the group it was born into.

## Requirements

### Requirement: A command runs from the working root
The machine SHALL start every command with the working root as its directory.

#### Scenario: A relative path in a command
- **WHEN** a row runs `./tool src out`
- **THEN** the paths resolve against the working root

### Requirement: A command has two spellings
The machine SHALL run a command spelled as a string through the shell — `sh -c` and the line — and a command spelled as a list as the argv itself.

#### Scenario: A shell line
- **WHEN** a row's `run` is `"./hello && cat out.txt"`
- **THEN** the shell interprets the operators

#### Scenario: An argv
- **WHEN** a row's `run` is `["./hello", "x", "y"]`
- **THEN** the program runs with exactly those three arguments and no shell between

### Requirement: A command lives in its own process group
The machine SHALL start every command as the leader of a new process group, and SHALL take the whole group down when the command ends.

#### Scenario: Whatever the command left alive
- **WHEN** a command starts a server or a worker and exits
- **THEN** the machine sends a kill signal to the group and to the command
- **AND** waits, for at most one second, until the group is really gone

#### Scenario: A dying member
- **WHEN** a member of the group is slow to die
- **THEN** the machine's wait is bounded — the reaper has the rest

### Requirement: Every command runs under a deadline
The machine SHALL cut a command that outlives the deadline — 300 seconds unless the zone pins another — by killing its process group.

#### Scenario: A hanging command
- **WHEN** a row's command is still running when its deadline passes
- **THEN** the group is killed
- **AND** the row is red with the fact `timed out after <duration> — the deadline defaults to 300 s; PUNCHTAPE_ROW_TIMEOUT names whole seconds`

### Requirement: The output is captured
The machine SHALL capture a command's standard output and standard error whole.

#### Scenario: What a row compares
- **WHEN** a row's expectation names `out`
- **THEN** the machine compares it against the captured standard output, byte for byte

#### Scenario: What is never compared
- **WHEN** a command writes to standard error
- **THEN** no expectation reads it — it is captured only so the machine can recognize a missing command

#### Scenario: Nothing comes in
- **WHEN** a command reads its standard input
- **THEN** it reads an empty stream, never the terminal

### Requirement: A command that cannot start is a red fact
The machine SHALL record a command that failed to launch as red, with the fact `launch: <error>`, and with the exit code −1.

#### Scenario: A program the launch cannot find
- **WHEN** an argv names a program the operating system cannot start
- **THEN** the row is red with `launch: <the operating system's error>`

#### Scenario: A wait that cannot be answered
- **WHEN** a command finished but its status could not be collected
- **THEN** the row is red with `launch: wait: <error>`

### Requirement: A missing command carries its remedy
The machine SHALL add one hint to a row that ended with the shell's "command not found" code 127 or wrote "command not found" on its standard error.

#### Scenario: The hint
- **WHEN** a row's command is not found
- **THEN** beside the broken expectation the fact list carries `hint: the command was not found in the row's PATH — rows run with the PATH and HOME of the shell that runs the machine plus the .punchtape/env pins; make the command reachable from that shell, pin it (KEY=VALUE, relative paths only) or call project files by explicit relative path`

#### Scenario: No hint for a launch failure
- **WHEN** the command failed to launch or timed out
- **THEN** no hint is added

### Requirement: Scratch space is the zone's own
The machine SHALL point commands that need temporary files at `.punchtape/tmp`, which does not exist until a command creates it and which is gone when the run ends.

#### Scenario: A row writes a file
- **WHEN** a row needs a temporary file
- **THEN** it creates `.punchtape/tmp` itself and writes there
