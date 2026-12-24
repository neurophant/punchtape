// SPDX-License-Identifier: MIT

package doc

// The document's bytes: one strict decode and one canonical
// marshal. The decode refuses everything the machine does not write
// or mean — a second document, anchors, aliases, tags, merge keys,
// unknown fields, duplicate keys — so a trap cannot ride in through
// the format. The marshal is deterministic: the same document gives
// the same bytes, every time, in every session; reformatting a
// submission changes nothing because comparison happens after
// normalization (decode → canonical bytes). The writer emits only
// what the reader reads: a value and its canonical bytes are one
// fact, read back exactly.

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/ast"
	"github.com/goccy/go-yaml/parser"
	"github.com/goccy/go-yaml/printer"
	"github.com/goccy/go-yaml/token"
)

// Decode — one document from bytes, strict.
func Decode(data []byte) (Document, error) {
	if err := armor(data); err != nil {
		return Document{}, err
	}
	var d Document
	if err := yaml.UnmarshalWithOptions(data, &d, yaml.Strict()); err != nil {
		return Document{}, oneLine(err)
	}
	return d, nil
}

// Canonical — the one canonical spelling of the machine's YAML:
// two-space indent, a list under its key like every other nested
// value, map keys sorted, struct fields in declaration order. A
// string is written plain only where its plain spelling reads back
// to the very same value; every other string — several lines, a tab,
// a carriage return, a spelling the format gives another meaning —
// is written quoted with its escapes, never as a block. The same
// value always marshals to the same bytes; a document, a behavior,
// a row, a command and a journal record all share it.
func Canonical(v any) []byte {
	// The model is plain scalar/slice/map data: encode cannot fail.
	node, _ := yaml.ValueToNode(v, yaml.Indent(2), yaml.IndentSequence(true))
	quoteUnplain(node)
	var buf bytes.Buffer
	var p printer.Printer
	buf.Write(p.PrintNode(node))
	return buf.Bytes()
}

// quoteUnplain — every string of the encoded tree that the plain
// spelling would not read back exactly, quoted where it stands. A
// value the library already quoted opens with a quote character: a
// plain value never does, so that one is left as it stands.
func quoteUnplain(n ast.Node) {
	switch t := n.(type) {
	case *ast.StringNode:
		if strings.HasPrefix(t.Value, `"`) || plainExact(t.Value) {
			return
		}
		quoted := strconv.Quote(t.Value)
		t.Value, t.Token.Value, t.Token.Origin = quoted, quoted, quoted
	case *ast.MappingNode:
		for _, v := range t.Values {
			quoteUnplain(v.Key)
			quoteUnplain(v.Value)
		}
	case *ast.SequenceNode:
		for _, v := range t.Values {
			quoteUnplain(v)
		}
	}
}

// plainExact — whether a string written plain reads back as itself:
// one line of printable runes, no tab, neither led nor closed by a
// space, and spelled by the library neither as a reserved word, nor
// a number, nor a timestamp — and neither opened by the explicit
// key's `? ` nor closed by the merge key's `<<`, which a key's own
// colon would complete: spellings the format gives another meaning.
func plainExact(v string) bool {
	if v == "" || strings.ContainsAny(v, "\t\n\r") || strings.HasPrefix(v, "? ") || strings.HasSuffix(v, "<<") {
		return false
	}
	for _, r := range v {
		if r != ' ' && !unicode.IsPrint(r) {
			return false
		}
	}
	return !token.IsNeedQuoted(v) && token.New(v, v, &token.Position{}).Type == token.StringType
}

// Marshal — the document's canonical bytes.
func Marshal(d Document) []byte {
	return Canonical(d)
}

// Normalize — a submission's bytes to its canonical spelling and
// model: what the machine compares and journals.
func Normalize(data []byte) (Document, []byte, error) {
	d, err := Decode(data)
	if err != nil {
		return Document{}, nil, err
	}
	return d, Marshal(d), nil
}

// UnmarshalYAML — the command's two spellings: a string (a shell
// line) or a list of strings (an argv). Anything else is a refusal.
func (c *Cmd) UnmarshalYAML(u func(interface{}) error) error {
	var v any
	_ = u(&v) // a node that yields nothing is the default refusal below
	switch t := v.(type) {
	case string:
		c.Line, c.Argv = t, nil
		return nil
	case []any:
		argv := make([]string, 0, len(t))
		for _, item := range t {
			word, ok := item.(string)
			if !ok {
				return fmt.Errorf("run: an argv list carries strings only")
			}
			argv = append(argv, word)
		}
		if len(argv) == 0 {
			return fmt.Errorf("run: an argv list must carry at least one word")
		}
		c.Line, c.Argv = "", argv
		return nil
	default:
		return fmt.Errorf("run: one command — a string line or an argv list")
	}
}

// MarshalYAML — the command's canonical spelling: the author's own
// form rides unchanged — an argv list as a list, a shell line as a
// line. The value is the library's to lay out.
func (c Cmd) MarshalYAML() (any, error) {
	if c.Argv != nil {
		return c.Argv, nil
	}
	return c.Line, nil
}

// Key — the command's identity as a row's merge key: its canonical
// bytes. A re-spelled run is a new run — the standing one stands.
func (c Cmd) Key() string {
	// A string or a list of strings always marshals.
	return string(Canonical(c))
}

// armor — the pre-decode walk: exactly one document, no anchors,
// aliases, tags or merge keys anywhere. The library would accept
// several of these silently; the machine does not. A tab in
// indentation is the parser's own refusal — the bytes are never
// scanned ahead of it: a block scalar's content may carry any
// character, a tab after its content indentation included.
func armor(data []byte) error {
	file, err := parser.ParseBytes(data, parser.ParseComments)
	if err != nil {
		return oneLine(err)
	}
	if len(file.Docs) != 1 {
		return fmt.Errorf("exactly one document expected, found %d", len(file.Docs))
	}
	return walk(file.Docs[0].Body)
}

// walk — the node tree of the one document.
func walk(n ast.Node) error {
	switch t := n.(type) {
	case *ast.AnchorNode:
		return fmt.Errorf("anchor &%s: anchors are refused", t.Name)
	case *ast.AliasNode:
		return fmt.Errorf("alias *%s: aliases are refused", t.Value)
	case *ast.TagNode:
		return fmt.Errorf("tag %s: tags are refused", t.Start.Value)
	case *ast.MergeKeyNode:
		return fmt.Errorf("merge key <<: merge keys are refused")
	case *ast.MappingNode:
		for _, v := range t.Values {
			if err := walk(v.Key); err != nil {
				return err
			}
			if err := walk(v.Value); err != nil {
				return err
			}
		}
		return nil
	case *ast.SequenceNode:
		for _, item := range t.Values {
			if err := walk(item); err != nil {
				return err
			}
		}
		return nil
	default:
		return nil
	}
}

// oneLine — errors carry source excerpts on their own lines; the
// machine's face wants one line per refusal. The caller passes a
// non-nil error.
func oneLine(err error) error {
	msg := strings.TrimSpace(err.Error())
	if i := strings.IndexByte(msg, '\n'); i >= 0 {
		msg = msg[:i]
	}
	return fmt.Errorf("%s", msg)
}
