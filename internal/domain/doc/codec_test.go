// SPDX-License-Identifier: MIT

// The writer's and the reader's battery: the writer emits only what
// the reader reads — a pin with tab-leading lines, a carriage return,
// a spelling the format gives another meaning and a key with a line
// break all read back exactly, and over generated values every
// behavior does; a tab in indentation stays the parser's own refusal.
package doc

import (
	"bytes"
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"testing/quick"
)

// TestMultilinePinReadsBackExact — a behavior whose pinned output
// carries lines beginning with a tab is written as one quoted line,
// never as a block, and reads back equal; the read value writes to the
// same bytes.
func TestMultilinePinReadsBackExact(t *testing.T) {
	pin := "package main\n\nfunc f() {\n\tconst (\n\t\ta = 1\n\t)\n}\n"
	want := Behavior{
		ID: "code/const", Name: "The constant block", Prose: "The block with its tab-indented lines.",
		Rows: []Row{{Run: Cmd{Line: "cat code.go"}, Expect: Expect{Out: pin}}},
	}
	data := MarshalBehavior(want)
	if !bytes.Contains(data, []byte(`out: "package main\n\nfunc f() {\n\tconst (`)) || bytes.Contains(data, []byte("out: |")) {
		t.Fatalf("the pin must be written as one quoted line with its escapes:\n%s", data)
	}
	got, err := DecodeBehavior(data)
	if err != nil {
		t.Fatalf("the writer's own bytes must read: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("the pin must read back equal: %q", got.Rows[0].Expect.Out)
	}
	if !bytes.Equal(MarshalBehavior(got), data) {
		t.Fatalf("the read value must write back to the same bytes")
	}
}

// TestWhatThePlainSpellingWouldChangeReadsBackExact — the strings a
// plain or a block spelling does not read back as itself: a carriage
// return, a tab on one line, white space alone, a spelling the format
// resolves to another scalar, a key with a line break, a key the
// merge sign would close, a string the explicit key's sign would open.
// Each is written quoted and reads back equal.
func TestWhatThePlainSpellingWouldChangeReadsBackExact(t *testing.T) {
	pinned := func(out string) Behavior {
		return Behavior{Rows: []Row{{Expect: Expect{Out: out}}}}
	}
	run := func(run Cmd) Behavior {
		return Behavior{Rows: []Row{{Run: run}}}
	}
	files := func(key, body string) Behavior {
		return Behavior{Rows: []Row{{Expect: Expect{Files: map[string]string{key: body}}}}}
	}
	for _, tc := range []struct {
		name string
		want Behavior
	}{
		{"a lone carriage return in a pin", pinned("50%\rdone")},
		{"a Windows line break in a pin", pinned("a\r\nb\r\n")},
		{"a tab on one line in a pin", pinned("a\tb")},
		{"a tab in a shell line", run(Cmd{Line: "printf 'a\tb'"})},
		{"a tab in an argv word", run(Cmd{Argv: []string{"printf", "a\tb"}})},
		{"a line break alone", pinned("\n")},
		{"a tab alone", Behavior{Prose: "\t"}},
		{"spaces alone in a file", files("out.txt", "  ")},
		{"a spelling that resolves to a float", Behavior{Prose: ".inf", Name: ".nan"}},
		{"a spelling that resolves to a boolean", Behavior{Prose: "y", Name: "n"}},
		{"a file key with a line break", files("a\nb", "ok")},
		{"a file key closed by the merge sign", files("<<", "ok")},
		{"a file key ending in the merge sign", files("a<<", "ok")},
		{"a prose opening with the explicit key's sign", Behavior{Prose: "? why not"}},
		{"a shell line opening with the explicit key's sign", run(Cmd{Line: "? echo hi"})},
		{"an argv word opening with the explicit key's sign", run(Cmd{Argv: []string{"? echo", "hi"}})},
		{"a file body with a carriage return", files("out.txt", "a\rb")},
		{"a control character", Behavior{Prose: "a\x00b\x1bc"}},
	} {
		want := tc.want
		want.ID, want.Name, want.Prose = "x/y", orDefault(want.Name, "n"), orDefault(want.Prose, "p")
		// A behavior always carries a row; a row less case gets one.
		if want.Rows == nil {
			want.Rows = []Row{{Run: Cmd{Line: "true"}}}
		}
		data := MarshalBehavior(want)
		if bytes.Contains(data, []byte(": |")) {
			t.Errorf("%s: nothing is written as a block:\n%s", tc.name, data)
		}
		got, err := DecodeBehavior(data)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s must read back exact: %v %+v", tc.name, err, got)
		}
	}
}

// TestSpellingsWithAnotherMeaningReadBackExact — the plain spellings
// a YAML reader may resolve to another scalar, and the signs the
// format gives a role: each written string reads back as it was.
func TestSpellingsWithAnotherMeaningReadBackExact(t *testing.T) {
	for _, s := range []string{
		".inf", ".Inf", ".INF", "+.inf", "-.inf", ".nan", ".NaN", ".NAN",
		"y", "Y", "n", "N", "on", "off", "yes", "no", "true", "True", "false", "null", "Null", "~",
		"1e3", "12:30", "1:2:3", "1:30:00.5", "0o17", "0x1F", "0b101", "1_000", "+1", ".5", "5.",
		"2026-12-23", "2026-12-23T10:00:00Z",
		"...", "---", "<<", "<< x", "a<<b", "=", "!!str", "?", ":", "-", ",", "#", "|", ">", "%", "@", "`", "'", "\"", "\\", "[", "]", "{", "}",
	} {
		want := Behavior{ID: "x/y", Name: "n", Prose: s, Rows: []Row{{Run: Cmd{Line: "true"}, Expect: Expect{Out: s, Files: map[string]string{"out.txt": s}}}}}
		got, err := DecodeBehavior(MarshalBehavior(want))
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%q must read back exact: %v got %+v", s, err, got)
		}
	}
}

// TestTabIndentationRefusedByParser — the bytes are never scanned
// ahead of the parser: a tab in indentation is its own refusal, one
// line naming the place and the tab; the content of a block scalar,
// a quoted or a plain tab and a tab before a list entry read.
func TestTabIndentationRefusedByParser(t *testing.T) {
	for _, tc := range []struct{ name, in string }{
		{"a tab as the whole indent of a top-level key", "work: w\n\tbuild: x\n"},
		{"a tab before a list item", "notes:\n\t- kind: work\n"},
		{"a tab then two spaces before a nested key", "notes:\n  - kind: work\n\t  text: t\n"},
		{"spaces then a tab before a nested key", "notes:\n  - kind: work\n \t  text: t\n"},
		{"a tab before an item of a nested sequence", "notes:\n  - refs:\n\t    - D1\n"},
		{"a tab in a mapping under a sequence item", "notes:\n  -\n\tkind: work\n"},
		{"a tab in the indent of a key after a block scalar", "work: |\n  x\n\tbuild: b\n"},
		{"a tab before a nested key two levels deep", "requirements:\n  - id: R1\n\t    lines: [D1]\n"},
		{"a tab in the indent of a key after a nested list", "requirements:\n  - id: R1\n    lines:\n      - D1\n\t    prose: p\n"},
		{"a tab before the first key of the document", "\twork: w\n"},
	} {
		_, err := Decode([]byte(tc.in))
		if err == nil {
			t.Errorf("%s must be refused", tc.name)
			continue
		}
		msg := err.Error()
		if strings.ContainsAny(msg, "\n") || !(strings.Contains(msg, "tab") || strings.Contains(msg, "'\t'")) {
			t.Errorf("%s: one line naming the tab, got %q", tc.name, msg)
		}
	}
	for _, tc := range []struct{ name, in string }{
		{"a literal block with a tab after the content indent", "work: |\n  package main\n  \tconst (\n"},
		{"a folded block with a tab after the content indent", "work: >-\n  package main\n  \tconst (\n"},
		{"a quoted scalar holding a tab", "work: \"a\\tb\"\n"},
		{"a plain scalar with a tab inside", "work: a\tb\n"},
		{"a tab after spaces before a list entry", "notes:\n \t- kind: work\n"},
	} {
		if _, err := Decode([]byte(tc.in)); err != nil {
			t.Errorf("%s must read: %v", tc.name, err)
		}
	}
}

// anyString — any string the world may hand the writer: the
// printable, the punctuation the format gives a meaning, the control
// characters and the line separators libraries read apart.
type anyString string

// Generate — a string of up to size+1 runes of the pool, any of them.
func (anyString) Generate(r *rand.Rand, size int) reflect.Value {
	pool := []rune("abzAZ019 _-.:,#|>\"'&*!?%`\\@()[]{}{}~?" +
		"\t\n\r\x00\x1b\x7f\u00a0\u0085\ufeff\u2028\u2029" + "< абв漢字😀")
	out := make([]rune, r.Intn(size+1))
	for i := range out {
		out[i] = pool[r.Intn(len(pool))]
	}
	return reflect.ValueOf(anyString(string(out)))
}

// TestWriterReadsWhatItWrites — the writer emits only what the reader
// decodes: over generated names, prose, pinned outputs, commands and
// expected files, each behavior marshals and decodes to an equal
// value.
func TestWriterReadsWhatItWrites(t *testing.T) {
	writes := func(name, prose, out, line, file, body anyString) bool {
		want := Behavior{
			ID: "gen/one", Name: string(name), Prose: string(prose),
			Rows: []Row{
				{Run: Cmd{Line: string(line)}, Expect: Expect{Out: string(out), Files: map[string]string{string(file): string(body)}}},
				{Run: Cmd{Argv: []string{string(line), string(file)}}},
			},
		}
		got, err := DecodeBehavior(MarshalBehavior(want))
		return err == nil && reflect.DeepEqual(got, want)
	}
	if err := quick.Check(writes, &quick.Config{MaxCount: 300}); err != nil {
		t.Fatal(err)
	}
}

// orDefault — the string, or the stand-in for an empty one.
func orDefault(s, standIn string) string {
	if s == "" {
		return standIn
	}
	return s
}
