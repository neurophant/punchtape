// SPDX-License-Identifier: MIT

// The reader's law through the machine: pins the old reader refused
// at the next launch — a line beginning with a tab, a lone carriage
// return — are accepted, journaled and opened again.
package application

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/neurophant/punchtape/internal/domain/zone"
)

// TestPinsWithTabsAndCarriageReturnsSurviveTheNextLaunch — a
// behavior whose pins carry lines beginning with a tab and a lone
// carriage return is accepted, its rows green; the next launch opens
// the zone over the journal, the rows stand green, and the object the
// journal names holds the escapes, never a block.
func TestPinsWithTabsAndCarriageReturnsSurviveTheNextLaunch(t *testing.T) {
	root := newRoot(t)
	tabbed := "package main\n\nfunc f() {\n\tconst (\n\t\ta = 1\n\t)\n}\n"
	if err := os.WriteFile(filepath.Join(root, "code.go"), []byte(tabbed), 0o644); err != nil {
		t.Fatal(err)
	}
	writeZone(t, root, zone.InboxSlot, fmt.Sprintf(`
work: pins with a tab and a carriage return
intents:
    - {lines: [D1], outcome: work, prose: "the tool and its check, told again"}
requirements:
    - {id: R1, lines: [D1], prose: the tool and its check}
behaviors:
    - id: code/const
      name: The constant block
      prose: The block with its tab-indented lines and a progress line, pinned by their bytes.
      claims:
        - code.go:1-7
      covers: [R1]
      rows:
        - run: cat code.go
          expect:
            out: "package main\n\nfunc f() {\n\tconst (\n\t\ta = 1\n\t)\n}\n"
        - run: printf '50%%%%\rdone\n'
          expect:
            out: "50%%\rdone\n"
`))
	runIn(t, root)
	want := "- code/const: 2 rows — 2 green"
	if state := zoneFile(t, root, zone.StateFile); !strings.Contains(state, want) {
		t.Fatalf("the first launch must leave both rows green, state:\n%s", state)
	}
	runIn(t, root)
	if state := zoneFile(t, root, zone.StateFile); !strings.Contains(state, want) {
		t.Fatalf("the next launch must open the zone over the journal, state:\n%s", state)
	}
	objects := filepath.Join(root, zone.Dirname, zone.ObjectsDir)
	var stored []byte
	err := filepath.WalkDir(objects, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if bytes.Contains(data, []byte("id: code/const")) {
			stored = data
		}
		return nil
	})
	if err != nil || stored == nil {
		t.Fatalf("the journal must name the behavior's object: %v", err)
	}
	for _, want := range []string{`out: "package main\n\nfunc f() {\n\tconst (`, `out: "50%\rdone\n"`} {
		if !strings.Contains(string(stored), want) {
			t.Fatalf("the object must carry the pin's escapes %q:\n%s", want, stored)
		}
	}
	if strings.Contains(string(stored), "out: |") {
		t.Fatalf("the object must carry no block:\n%s", stored)
	}
}
