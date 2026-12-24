// SPDX-License-Identifier: MIT

// An execution's output that is not text never enters a record: it
// rides the object store whole, the record keeps its digest and its
// address, and the next launch opens the zone.
package application

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/neurophant/punchtape/internal/domain"
	"github.com/neurophant/punchtape/internal/domain/zone"
)

// TestOutputThatIsNotTextRidesTheStore — bytes outside UTF-8 in an
// execution's output go whole to the object store; a NUL and a text in
// UTF-8 stay in the record. Every launch after opens the zone.
func TestOutputThatIsNotTextRidesTheStore(t *testing.T) {
	for _, c := range []struct {
		name, command, output string
		inline                bool
	}{
		{"bytes outside UTF-8", `printf '\377\376x\n'`, "\xff\xfex\n", false},
		{"a NUL", `printf 'a\000b\n'`, "a\x00b\n", true},
		{"a text in UTF-8", `printf '\303\251\302\240\n'`, "\u00e9\u00a0\n", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := newRoot(t)
			writeZone(t, root, zone.InboxSlot, "work: an execution whose output is "+c.name+
				"\nintents:\n    - {lines: [D1], outcome: execute, prose: the bytes answer, run: \""+
				strings.ReplaceAll(c.command, `\`, `\\`)+"\"}\n")
			runIn(t, root)
			journal := journalText(t, root)
			if !strings.Contains(journal, "stdout-digest: "+domain.Digest([]byte(c.output))) {
				t.Fatalf("the record must carry the digest of the raw bytes:\n%s", journal)
			}
			if inline := !strings.Contains(journal, "stdout-addr: "); inline != c.inline {
				t.Fatalf("the output rides the record: got %v, want %v:\n%s", inline, c.inline, journal)
			}
			objects, err := filepath.Glob(filepath.Join(root, zone.Dirname, zone.JournalDir, "objects", "*", "*"))
			if err != nil {
				t.Fatal(err)
			}
			held := false
			for _, object := range objects {
				data, err := os.ReadFile(object)
				if err != nil {
					t.Fatal(err)
				}
				held = held || bytes.Equal(data, []byte(c.output))
			}
			if held == c.inline {
				t.Fatalf("the object store holds the output: got %v, want %v", held, !c.inline)
			}
			// The zone opens over the record on every later launch.
			runIn(t, root)
		})
	}
}
