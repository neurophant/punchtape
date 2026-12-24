// SPDX-License-Identifier: MIT

package application

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/neurophant/punchtape/internal/domain/journal"
	"github.com/neurophant/punchtape/internal/domain/zone"
)

// TestEmptyJournalIsRefusedByName — a journal directory made by hand
// is not an instance: the launch refuses by name, writes nothing and
// leaves the directory as it found it.
func TestEmptyJournalIsRefusedByName(t *testing.T) {
	mountPorts()
	root := t.TempDir()
	writeZone(t, root, zone.DemandsSlot, "a checked tool")
	journalDir := filepath.Join(root, zone.Dirname, zone.JournalDir)
	if err := os.MkdirAll(journalDir, 0o755); err != nil {
		t.Fatal(err)
	}
	var term bytes.Buffer
	if code := Run(root, &term); code != 1 {
		t.Fatalf("an empty journal must refuse, exit %d: %s", code, term.String())
	}
	want := "punchtape: the journal directory .punchtape/journal is empty — an instance is born by a record, never by a directory; remove the empty directory and run again\n"
	if term.String() != want {
		t.Fatalf("the refusal is exactly one line naming the directory:\nwant: %q\ngot:  %q", want, term.String())
	}
	entries, err := os.ReadDir(journalDir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("the journal directory must stay empty: %v %v", err, entries)
	}
	for _, name := range []string{zone.StateFile, zone.ContractFile, zone.ReportFile} {
		if _, serr := os.Stat(filepath.Join(root, zone.Dirname, name)); !os.IsNotExist(serr) {
			t.Fatalf("the refusal must write no page — %s stands: %v", name, serr)
		}
	}
}

// TestJournalWithoutBirthIsRefused — records that carry no birth record
// first are not an instance either: the owner archives and starts fresh.
func TestJournalWithoutBirthIsRefused(t *testing.T) {
	mountPorts()
	root := newBornRoot(t)
	records, err := journalRecords(t, root)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) < 2 || records[0].Kind != journal.KindBirth {
		t.Fatalf("the born zone must open with a birth record: %+v", records)
	}
	// The first epoch keeps its second record and loses its birth.
	var b strings.Builder
	b.WriteString("---\n")
	b.Write(journal.MarshalRecord(records[1]))
	if err := os.WriteFile(epochPaths(t, root)[0], []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	var term bytes.Buffer
	if code := Run(root, &term); code != 1 {
		t.Fatalf("a journal without its birth must refuse, exit %d: %s", code, term.String())
	}
	want := "punchtape: the journal carries records but no birth record first — it was not born by a machine; archive it (cp -r .punchtape .punchtape-archive) and start fresh\n"
	if term.String() != want {
		t.Fatalf("the refusal is exactly one line with the recipe inside:\nwant: %q\ngot:  %q", want, term.String())
	}
}

// unbornRoot — a root whose stream carries one line and whose journal
// directory holds exactly the epoch files given by name and bytes: a
// birth that died inside its first append, or a hand made to look like it.
func unbornRoot(t *testing.T, epochs map[string][]byte) string {
	t.Helper()
	root := t.TempDir()
	writeZone(t, root, zone.DemandsSlot, "a checked tool")
	journalDir := filepath.Join(root, zone.Dirname, zone.JournalDir)
	if err := os.MkdirAll(journalDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, data := range epochs {
		if err := os.WriteFile(filepath.Join(journalDir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// assertJournalKept — the journal directory holds exactly the files and
// bytes it was given, no sidecar among them, and the zone carries no page
// of the machine.
func assertJournalKept(t *testing.T, root string, epochs map[string][]byte) {
	t.Helper()
	journalDir := filepath.Join(root, zone.Dirname, zone.JournalDir)
	entries, err := os.ReadDir(journalDir)
	if err != nil || len(entries) != len(epochs) {
		t.Fatalf("the journal directory must keep its %d files: %v %v", len(epochs), err, entries)
	}
	for name, data := range epochs {
		after, err := os.ReadFile(filepath.Join(journalDir, name))
		if err != nil || !bytes.Equal(after, data) {
			t.Fatalf("%s must stand as it was found: %v %q", name, err, after)
		}
	}
	for _, name := range []string{zone.StateFile, zone.ContractFile, zone.ReportFile} {
		if _, serr := os.Stat(filepath.Join(root, zone.Dirname, name)); !os.IsNotExist(serr) {
			t.Fatalf("the refusal must write no page — %s stands: %v", name, serr)
		}
	}
}

// birthsAfterRecipe — the recipe's one act, done: the journal directory
// removed, and the next launch births the zone over the standing stream.
func birthsAfterRecipe(t *testing.T, root string) {
	t.Helper()
	if err := os.RemoveAll(filepath.Join(root, zone.Dirname, zone.JournalDir)); err != nil {
		t.Fatal(err)
	}
	var term bytes.Buffer
	if code := Run(root, &term); code != 0 {
		t.Fatalf("the recipe must birth the zone in one act, exit %d: %s", code, term.String())
	}
	records, err := journalRecords(t, root)
	if err != nil || len(records) == 0 || records[0].Kind != journal.KindBirth {
		t.Fatalf("the zone must stand born on a birth record: %v %+v", err, records)
	}
}

// TestOneEpochWithoutRecordIsRefusedWithRecipe — one epoch file and no
// record is a birth that died before its record: the launch refuses by
// name, writes nothing, and its recipe is one act.
func TestOneEpochWithoutRecordIsRefusedWithRecipe(t *testing.T) {
	mountPorts()
	epochs := map[string][]byte{"epoch-00001.yaml": nil}
	root := unbornRoot(t, epochs)
	var term bytes.Buffer
	if code := Run(root, &term); code != 1 {
		t.Fatalf("a journal of one empty file must refuse, exit %d: %s", code, term.String())
	}
	want := "punchtape: the journal carries one epoch file and no record — an instance is born by a record, never by a file; remove the journal directory .punchtape/journal and run again to birth it anew\n"
	if term.String() != want {
		t.Fatalf("the refusal is exactly one line with the recipe inside:\nwant: %q\ngot:  %q", want, term.String())
	}
	assertJournalKept(t, root, epochs)
	birthsAfterRecipe(t, root)
}

// TestCutBirthRecordIsRefusedWithRecipe — a birth record cut mid-write is
// a zone that was not born: the launch refuses with the recipe, leaves
// the file as it found it — no quarantine, no repair — and the recipe is
// one act.
func TestCutBirthRecordIsRefusedWithRecipe(t *testing.T) {
	mountPorts()
	whole := journal.MarshalRecord(journal.Record{Kind: journal.KindBirth, Birth: &journal.Birth{Version: Version}})
	epochs := map[string][]byte{"epoch-00001.yaml": append([]byte("---\n"), whole[:len(whole)/2]...)}
	root := unbornRoot(t, epochs)
	var term bytes.Buffer
	if code := Run(root, &term); code != 1 {
		t.Fatalf("a cut birth record must refuse, exit %d: %s", code, term.String())
	}
	want := "punchtape: the birth record is cut mid-write — the zone was not born and nothing stands in it; remove the journal directory .punchtape/journal and run again to birth it anew\n"
	if term.String() != want {
		t.Fatalf("the refusal is exactly one line with the recipe inside:\nwant: %q\ngot:  %q", want, term.String())
	}
	assertJournalKept(t, root, epochs)
	birthsAfterRecipe(t, root)
}

// TestDamagedFirstRecordKeepsTheDamageLines — a first record damaged in
// any other way than a cut, and a journal of several files whose first
// record is cut or missing, are damage by hand: the damage lines are the
// answer and no recipe rides them.
func TestDamagedFirstRecordKeepsTheDamageLines(t *testing.T) {
	mountPorts()
	birth := append([]byte("---\n"), journal.MarshalRecord(journal.Record{Kind: journal.KindBirth, Birth: &journal.Birth{Version: Version}})...)
	later := append([]byte("---\n"), journal.MarshalRecord(journal.Record{Kind: journal.KindRun, Run: &journal.Run{N: 1}})...)
	for _, c := range []struct {
		name   string
		epochs map[string][]byte
		want   string
	}{
		{"one byte changed inside the birth record", map[string][]byte{"epoch-00001.yaml": bytes.Replace(birth, []byte("kind: birth"), []byte("kind: xirth"), 1)},
			"punchtape: journal: record 0 of %s does not parse: record kind \"xirth\" carries no payload of its kind\n"},
		{"a first record cut under a later file", map[string][]byte{"epoch-00001.yaml": birth[:len(birth)/2], "epoch-00002.yaml": later},
			"punchtape: journal: record 0 of %s does not parse: record cut mid-line\n"},
		{"a first file without a record under a later file", map[string][]byte{"epoch-00001.yaml": nil, "epoch-00002.yaml": later},
			"punchtape: the journal carries records but no birth record first — it was not born by a machine; archive it (cp -r .punchtape .punchtape-archive) and start fresh\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := unbornRoot(t, c.epochs)
			var term bytes.Buffer
			if code := Run(root, &term); code != 1 {
				t.Fatalf("damage by hand must refuse, exit %d: %s", code, term.String())
			}
			want := c.want
			if strings.Contains(want, "%s") {
				want = fmt.Sprintf(want, filepath.Join(root, zone.Dirname, zone.JournalDir, "epoch-00001.yaml"))
			}
			if term.String() != want {
				t.Fatalf("the damage line is exactly the one that stands:\nwant: %q\ngot:  %q", want, term.String())
			}
			assertJournalKept(t, root, c.epochs)
		})
	}
}
