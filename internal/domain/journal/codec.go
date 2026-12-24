// SPDX-License-Identifier: MIT

package journal

// The record's bytes: the journal's own strict codec. Records are
// machine-written only — decode accepts exactly what marshal
// produces: strict fields, and a byte-exact decode→marshal round
// trip. A record that re-marshals differently is not a fact the
// machine wrote — a torn write or a hand edit, refused by name. No
// string of a record carries bytes that are not UTF-8: the format's
// escapes name characters, never bytes, so such a string never reads
// back exact — command output that is not text rides the object store.

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/neurophant/punchtape/internal/domain/doc"
)

// ErrCut — a record whose last line is not closed: its write was cut
// before the end. The codec's own named answer, so a caller tells a
// write cut from a record damaged by hand.
var ErrCut = errors.New("record cut mid-line")

// MarshalRecord — one record's canonical bytes.
func MarshalRecord(rec Record) []byte {
	return doc.Canonical(rec)
}

// DecodeRecord — one record from its bytes, strict and round-trip
// exact.
func DecodeRecord(data []byte, rec *Record) error {
	if len(data) == 0 || data[len(data)-1] != '\n' {
		return ErrCut
	}
	if err := yaml.UnmarshalWithOptions(data, rec, yaml.Strict()); err != nil {
		return oneLine(err)
	}
	if !shaped(rec) {
		return fmt.Errorf("record kind %q carries no payload of its kind", rec.Kind)
	}
	if !bytes.Equal(MarshalRecord(*rec), data) {
		return fmt.Errorf("record does not round-trip byte-exact")
	}
	return nil
}

// shaped — exactly one payload stands and it is the kind's own.
func shaped(rec *Record) bool {
	slots := []struct {
		kind    string
		present bool
	}{
		{KindBirth, rec.Birth != nil},
		{KindSubmission, rec.Submission != nil},
		{KindDemandAppend, rec.DemandAppend != nil},
		{KindNoNewDemands, rec.NoNewDemands != nil},
		{KindRun, rec.Run != nil},
		{KindVerdict, rec.Verdict != nil},
		{KindRefusal, rec.Refusals != nil},
		{KindCompletion, rec.Completed != nil},
		{KindExecution, rec.Execution != nil},
		{KindTreeLock, rec.TreeLock != nil},
	}
	own, filled := false, 0
	for _, s := range slots {
		if !s.present {
			continue
		}
		filled++
		if s.kind == rec.Kind {
			own = true
		}
	}
	return own && filled == 1
}

// oneLine — the machine's face wants one line per refusal. The
// caller passes a non-nil error.
func oneLine(err error) error {
	msg := strings.TrimSpace(err.Error())
	if i := strings.IndexByte(msg, '\n'); i >= 0 {
		msg = msg[:i]
	}
	return fmt.Errorf("%s", msg)
}
