// SPDX-License-Identifier: MIT

package application

// The two windowed pages: a window carries the newest whole blocks
// that fit its byte limit and points to the ledger for the rest; the
// ledger carries everything; the state page names the four files by
// their bytes; and a run that moves only its number leaves the four
// files alone.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/neurophant/punchtape/internal/domain/zone"
)

// windowedZone — a zone whose two windows both hide something behind
// their pointers: a stream of seven hundred unresolved lines, sixty-four
// long notes, and one lesson that arrived after them.
func windowedZone(t *testing.T) string {
	t.Helper()
	mountPorts()
	root := t.TempDir()
	var stream strings.Builder
	for i := 1; i <= 700; i++ {
		fmt.Fprintf(&stream, "line %d of the long stream\n", i)
	}
	writeZone(t, root, zone.DemandsSlot, stream.String())
	runIn(t, root)
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "in.txt"), []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	var notes strings.Builder
	for i := 1; i <= 64; i++ {
		fmt.Fprintf(&notes, "    - {kind: work, text: note %d %s}\n", i, strings.Repeat("w", 560))
	}
	writeZone(t, root, zone.InboxSlot, fmt.Sprintf(`
work: the long notes and a red copy
notes:
%sbehaviors:
    - id: tool/copy
      name: The copy
      prose: Copies.
      claims:
        - src/in.txt:1-1
      rows:
        - run: cat src/in.txt > out.txt
          expect:
            files:
                out.txt: NOPE
`, notes.String()))
	runIn(t, root)
	writeZone(t, root, zone.InboxSlot, `
work: the heal of one
mandate: [{line: D1, target: tool/copy}]
behaviors:
    - id: tool/copy
      name: The copy
      prose: Copies.
      claims:
        - src/in.txt:1-1
      rows:
        - run: cat src/in.txt > out.txt
          expect:
            files:
                out.txt: ok
`)
	runIn(t, root)
	return root
}

// lineWith — the one line of a page that opens with the prefix.
func lineWith(page, prefix string) string {
	for _, line := range strings.Split(page, "\n") {
		if strings.HasPrefix(line, prefix) {
			return line
		}
	}
	return ""
}

// TestKnowledgePageIsAWindow — sixty-four notes and a lesson stand
// together past the limit: the page stays inside it with the newest
// note and the lesson on it, the oldest note behind a pointer that
// counts the earlier ones, and every entry on the ledger.
func TestKnowledgePageIsAWindow(t *testing.T) {
	root := windowedZone(t)
	page := zoneFile(t, root, zone.KnowledgeFile)
	ledger := zoneFile(t, root, zone.KnowledgeAllFile)
	if len(page) > pageWindow {
		t.Fatalf("the window carries %d bytes, the limit is %d:\n%s", len(page), pageWindow, page)
	}
	if !strings.Contains(page, "- [n64] (work) note 64 ") || !strings.Contains(page, "## lesson: ") {
		t.Fatalf("the newest note and the newest lesson stand on the window:\n%s", page)
	}
	if strings.Contains(page, "- [n1] ") {
		t.Fatalf("the oldest note stands behind the pointer:\n%s", page)
	}
	hidden := 64 - strings.Count(page, "- [n")
	if hidden <= 0 {
		t.Fatalf("the fixture must hide notes behind the pointer, hid %d:\n%s", hidden, page)
	}
	if pointer := fmt.Sprintf("… and %d earlier notes and 0 earlier lessons — see .punchtape/knowledge-all.md\n", hidden); !strings.Contains(page, pointer) {
		t.Fatalf("the pointer must count the earlier notes apart from the lessons, want %q:\n%s", pointer, page)
	}
	for i := 1; i <= 64; i++ {
		if got := strings.Count(ledger, fmt.Sprintf("- [n%d] ", i)); got != 1 {
			t.Fatalf("the ledger must carry note %d exactly once, carries %d:\n%s", i, got, ledger)
		}
	}
	if !strings.Contains(ledger, "## lesson: ") {
		t.Fatalf("the ledger carries the lesson:\n%s", ledger)
	}
	if !strings.HasPrefix(ledger, knowledgeAllHead) {
		t.Fatalf("the ledger carries its own head:\n%s", ledger)
	}
}

// TestTracePageIsAWindow — seven hundred lines stand together past the
// limit: the page stays inside it with the newest line on it, the
// oldest behind a pointer that counts the earlier lines, and every
// block on the ledger.
func TestTracePageIsAWindow(t *testing.T) {
	root := windowedZone(t)
	page := zoneFile(t, root, zone.TraceFile)
	ledger := zoneFile(t, root, zone.TraceAllFile)
	if len(page) > pageWindow {
		t.Fatalf("the window carries %d bytes, the limit is %d:\n%s", len(page), pageWindow, page)
	}
	if !strings.Contains(page, "D700 «line 700 of the long stream»\n├─ no intent — unresolved (no outcome)\n") {
		t.Fatalf("the newest line stands on the window:\n%s", page)
	}
	shown := strings.Count(page, "├─ ")
	if shown == 700 || strings.Contains(page, "D1 «line 1 of the long stream»") {
		t.Fatalf("the oldest lines stand behind the pointer:\n%s", page)
	}
	pointer := fmt.Sprintf("… and %d earlier lines — see .punchtape/trace-all.md\n", 700-shown)
	if !strings.HasPrefix(page, traceHead+pointer) {
		t.Fatalf("the pointer must open the window and count the earlier lines, want %q:\n%s", pointer, page)
	}
	if got := strings.Count(ledger, "├─ "); got != 700 {
		t.Fatalf("the ledger must carry every line's block, carries %d", got)
	}
	if !strings.HasPrefix(ledger, traceAllHead) {
		t.Fatalf("the ledger carries its own head:\n%s", ledger)
	}
}

// TestStateNamesThePageSizes — the two size lines of the state page
// carry the four files' own bytes and the windows' own counts.
func TestStateNamesThePageSizes(t *testing.T) {
	root := windowedZone(t)
	knowledge := zoneFile(t, root, zone.KnowledgeFile)
	trace := zoneFile(t, root, zone.TraceFile)
	want := []string{
		fmt.Sprintf("knowledge: %d notes, %d lessons — page %d bytes (newest %d notes, %d lessons), ledger knowledge-all.md %d bytes",
			64, 1, len(knowledge), strings.Count(knowledge, "- [n"), strings.Count(knowledge, ": runs "),
			len(zoneFile(t, root, zone.KnowledgeAllFile))),
		fmt.Sprintf("trace: %d lines — page %d bytes (newest %d lines), ledger trace-all.md %d bytes",
			700, len(trace), strings.Count(trace, "├─ "), len(zoneFile(t, root, zone.TraceAllFile))),
	}
	state := zoneFile(t, root, zone.StateFile)
	for i, prefix := range []string{"knowledge: ", "trace: "} {
		if got := lineWith(state, prefix); got != want[i] {
			t.Fatalf("the state must carry %q, carries %q:\n%s", want[i], got, state)
		}
	}
}

// TestStateNamesThePagesThatDoNotStand — a zone whose first run
// refuses: the trace and the two ledgers never stood, and the state
// reads zero bytes for each — the truth of the disk.
func TestStateNamesThePagesThatDoNotStand(t *testing.T) {
	mountPorts()
	root := t.TempDir()
	writeZone(t, root, zone.DemandsSlot, "a checked tool\n")
	writeZone(t, root, zone.InboxSlot, "\tbroken: [")
	runIn(t, root)
	state := zoneFile(t, root, zone.StateFile)
	for i, prefix := range []string{"knowledge: ", "trace: "} {
		want := []string{
			"knowledge: 0 notes, 0 lessons — page 36 bytes (newest 0 notes, 0 lessons), ledger knowledge-all.md 0 bytes",
			"trace: 1 lines — page 0 bytes (newest 1 lines), ledger trace-all.md 0 bytes",
		}[i]
		if got := lineWith(state, prefix); got != want {
			t.Fatalf("the state must carry %q, carries %q:\n%s", want, got, state)
		}
	}
}

// TestUnmovedWindowsKeepTheirFiles — the windows and the ledgers carry
// no run number: a run that only moved its number leaves the four files
// as they stand, while the state page is written anew.
func TestUnmovedWindowsKeepTheirFiles(t *testing.T) {
	root := windowedZone(t)
	names := []string{zone.TraceFile, zone.TraceAllFile, zone.KnowledgeFile, zone.KnowledgeAllFile, zone.StateFile}
	before := map[string]os.FileInfo{}
	for _, name := range names {
		info, err := os.Stat(filepath.Join(root, zone.Dirname, name))
		if err != nil {
			t.Fatal(err)
		}
		before[name] = info
	}
	// A pin moves the environment hash: every proof restales and is
	// re-earned green — a fact-changing run that moves no block.
	writeZone(t, root, zone.EnvSlot, "PUNCHTAPE_MOVED=1\n")
	runIn(t, root)
	for _, name := range names {
		after, err := os.Stat(filepath.Join(root, zone.Dirname, name))
		if err != nil {
			t.Fatal(err)
		}
		same := os.SameFile(before[name], after)
		if name == zone.StateFile && same {
			t.Fatalf("%s must be written anew: its head carries the run number", name)
		}
		if name != zone.StateFile && !same {
			t.Fatalf("%s must keep its file: nothing of it moved", name)
		}
	}
}
