// SPDX-License-Identifier: MIT

// The visible wait: what the machine says while it works goes to the
// progress stream — a command's start and end, a lock's wait — and an
// unending row is cut by its deadline every time it runs.
package application

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/neurophant/punchtape/internal/domain/zone"
	"github.com/neurophant/punchtape/internal/infrastructure/fsys"
	"github.com/neurophant/punchtape/internal/ports"
)

// progressTo — the progress stream replaced for one test and restored
// on its cleanup.
func progressTo(t *testing.T, w io.Writer) {
	t.Helper()
	old := ports.ProgressBind
	ports.ProgressBind = w
	t.Cleanup(func() { ports.ProgressBind = old })
}

// TestUnendingRowIsCutAndJournaledEveryTime — a row whose command
// never ends is cut by its deadline every time it runs: the launch
// returns, the journal carries the red fact with the deadline's whole
// law, and no process of the row survives. A claimed line then moves,
// the row stands stale, and the same is measured again.
func TestUnendingRowIsCutAndJournaledEveryTime(t *testing.T) {
	mountPorts()
	root := newRoot(t)
	src := filepath.Join(root, "src.txt")
	if err := os.WriteFile(src, []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeZone(t, root, zone.EnvSlot, "PUNCHTAPE_ROW_TIMEOUT=1\n")
	writeZone(t, root, zone.InboxSlot, `
work: a row that never ends
behaviors:
    - id: tool/forever
      name: Forever
      prose: A command that answers and then never ends.
      claims:
        - src.txt:1-1
      rows:
        - run: sh -c 'echo $$ > .punchtape/pid-probe; echo started; sleep 30'
          expect:
            rc: 0
            out: started
`)
	const fact = "timed out after 1s — the deadline defaults to 300 s; PUNCHTAPE_ROW_TIMEOUT names whole seconds; a row's command ends by itself — what never ends is not a row"
	for round := 1; round <= 2; round++ {
		runIn(t, root)
		if report := zoneFile(t, root, zone.ReportFile); !strings.Contains(report, fact) {
			t.Fatalf("round %d: the deadline must cut the row and name its whole law, report:\n%s", round, report)
		}
		// The row leaves its number beside the zone's managed files: the
		// temporary directory is wiped at the run's end.
		pid, err := strconv.Atoi(strings.TrimSpace(zoneFile(t, root, "pid-probe")))
		if err != nil {
			t.Fatalf("round %d: the row's own process number: %v", round, err)
		}
		// The null signal answers whether the process stands: a dead one
		// answers the library's own "already finished"; a live one is
		// killed before the test names it, never left behind.
		proc, err := os.FindProcess(pid)
		if err != nil {
			t.Fatalf("round %d: the row's own process: %v", round, err)
		}
		if err := proc.Signal(syscall.Signal(0)); !errors.Is(err, os.ErrProcessDone) {
			_ = proc.Kill()
			t.Fatalf("round %d: the row's process %d must be dead, the null signal answered %v", round, pid, err)
		}
		if journal := journalText(t, root); strings.Count(journal, fact) != round {
			t.Fatalf("round %d: the journal must carry the red fact once a run, got %d", round, strings.Count(journal, fact))
		}
		// The claimed line moves: the row stands stale and runs again.
		if err := os.WriteFile(src, []byte("two\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// journalText — every epoch's bytes, one text.
func journalText(t *testing.T, root string) string {
	t.Helper()
	epochs, err := filepath.Glob(filepath.Join(root, zone.Dirname, zone.JournalDir, "epoch-*.yaml"))
	if err != nil || len(epochs) == 0 {
		t.Fatalf("the journal's epochs: %v", err)
	}
	var out bytes.Buffer
	for _, epoch := range epochs {
		data, err := os.ReadFile(epoch)
		if err != nil {
			t.Fatal(err)
		}
		out.Write(data)
	}
	return out.String()
}

// TestProgressNamesTheRowAndItsTime — every command the machine runs
// is said on the progress stream, one line as it starts and one as it
// ends with its exit and its time; the terminal stays the one line.
func TestProgressNamesTheRowAndItsTime(t *testing.T) {
	mountPorts()
	root := newRoot(t)
	var progress bytes.Buffer
	progressTo(t, &progress)
	writeZone(t, root, zone.InboxSlot, `
work: a build and a row, both spoken
build: printf built
behaviors:
    - id: tool/hi
      name: Hi
      prose: Says hi.
      rows:
        - run: printf hi
          expect:
            rc: 0
            out: "hi\n"
`)
	var term bytes.Buffer
	if code := Run(root, &term); code != 0 {
		t.Fatalf("run exited %d: %s", code, term.String())
	}
	if lines := strings.Count(strings.TrimRight(term.String(), "\n"), "\n") + 1; term.Len() == 0 || lines != 1 {
		t.Fatalf("the terminal must stay one line, got %d:\n%s", lines, term.String())
	}
	said := progress.String()
	for _, want := range []string{
		"punchtape: run build — printf built — at most 5m0s\n",
		"punchtape: end build — exit 0 — ",
		"punchtape: run tool/hi/0 — printf hi — at most 5m0s\n",
		"punchtape: end tool/hi/0 — exit 0 — ",
	} {
		if !strings.Contains(said, want) {
			t.Fatalf("the progress stream must carry %q:\n%s", want, said)
		}
	}
}

// TestProgressSpeaksACommandOnOneLine — a command that carries a line
// break is said quoted with its escapes: the start line stays one
// physical line, and the stream's lines equal its events.
func TestProgressSpeaksACommandOnOneLine(t *testing.T) {
	mountPorts()
	root := newRoot(t)
	var progress bytes.Buffer
	progressTo(t, &progress)
	writeZone(t, root, zone.InboxSlot, `
work: a row whose command carries a line break
behaviors:
    - id: tool/two
      name: Two
      prose: Says two lines out of one word.
      rows:
        - run: ["printf", "line one\nline two\n"]
          expect:
            rc: 0
            out: "line one\nline two\n"
`)
	var term bytes.Buffer
	if code := Run(root, &term); code != 0 {
		t.Fatalf("run exited %d: %s", code, term.String())
	}
	said := progress.String()
	want := "punchtape: run tool/two/0 — \"printf line one\\nline two\\n\" — at most 5m0s\n"
	if !strings.Contains(said, want) {
		t.Fatalf("the progress stream must carry the command quoted on its one line, %q:\n%s", want, said)
	}
	// Two events were spoken — the start and the end — and each took
	// exactly one line.
	if lines := strings.Count(strings.TrimRight(said, "\n"), "\n") + 1; said == "" || lines != 2 {
		t.Fatalf("two events must take two lines, got %d:\n%s", lines, said)
	}
}

// firstByte — a writer that signals at its first byte.
type firstByte struct{ hit chan struct{} }

// Write — the bytes counted, the channel signaled once.
func (w firstByte) Write(p []byte) (int, error) {
	select {
	case w.hit <- struct{}{}:
	default:
	}
	return len(p), nil
}

// TestLockWaiterSaysSo — a launch that finds the zone's lock held
// says so on the progress stream before it waits, and goes on once the
// lock is free.
func TestLockWaiterSaysSo(t *testing.T) {
	root := newBornRoot(t)
	said := make(chan struct{}, 1)
	progressTo(t, firstByte{hit: said})
	release, err := (fsys.OS{}).Flock(filepath.Join(root, zone.Dirname, zone.RunLockFile))
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan int, 1)
	var term bytes.Buffer
	go func() { done <- Run(root, &term) }()
	select {
	case <-said:
	case <-time.After(5 * time.Second):
		t.Fatal("the waiter must say so within five seconds")
	}
	if err := release(); err != nil {
		t.Fatal(err)
	}
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("the waiting run must go on to its end, exited %d: %s", code, term.String())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the run must end once the lock is free")
	}
}

// TestProgressIntoTheTreeMovesTheTree — the error stream is no file of
// the tree: a pass that writes it into the tree moves the tree under
// the quiet intents, as any other move does.
func TestProgressIntoTheTreeMovesTheTree(t *testing.T) {
	root := newRoot(t)
	log, err := os.Create(filepath.Join(root, "run.log"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = log.Close() })
	progressTo(t, log)
	if err := os.WriteFile(filepath.Join(root, "hello"), []byte("#!/bin/sh\necho hello\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeZone(t, root, zone.InboxSlot, `
work: a quiet intent under a stream written into the tree
intents:
    - {lines: [D1], outcome: execute, prose: the command's own output answers, run: "./hello"}
behaviors:
    - id: hello/say
      name: say hello
      prose: prints hello
      claims: ["hello:1-2"]
      rows:
        - run: "./hello"
          expect:
            out: "hello\n"
`)
	runIn(t, root)
	state := zoneFile(t, root, zone.StateFile)
	if !strings.Contains(state, "next: the tree moved under answer/execute/describe intents (law:demand)") {
		t.Fatalf("the stream written into the tree must move the tree:\n%s\n%s", state, zoneFile(t, root, zone.ReportFile))
	}
}
