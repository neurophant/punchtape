// SPDX-License-Identifier: MIT

// The record codec's and the fold's battery: byte-exact round trips,
// the writer's law over generated records, the shaped-record law, the
// fold's merge semantics and its named refusals.
package journal

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"testing/quick"

	"github.com/neurophant/punchtape/internal/domain/doc"
)

func TestRecordRoundTripExact(t *testing.T) {
	rec := Record{Kind: KindBirth, Birth: &Birth{Addr: strings.Repeat("a", 64), Digest: strings.Repeat("b", 64)}}
	data := MarshalRecord(rec)
	var back Record
	if err := DecodeRecord(data, &back); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !bytes.Equal(MarshalRecord(back), data) {
		t.Fatalf("round trip must be byte-exact")
	}
	// A hand edit breaks the round trip: not a fact the machine wrote
	// — and not a cut either: the cut is its own named answer.
	tampered := bytes.Replace(data, []byte("birth"), []byte("burth"), 1)
	if err := DecodeRecord(tampered, new(Record)); err == nil || errors.Is(err, ErrCut) {
		t.Fatalf("a tampered record must be refused, and not as a cut: %v", err)
	}
	if err := DecodeRecord(append(data, 'x'), new(Record)); !errors.Is(err, ErrCut) {
		t.Fatalf("a record without the closing newline must be refused as a cut: %v", err)
	}
}

func TestShapedRecords(t *testing.T) {
	bad := []Record{
		{Kind: "bogus"},
		{Kind: KindBirth},
		{Kind: KindRun, Run: &Run{N: 1}, Birth: &Birth{Addr: "a", Digest: "d"}},
		{Kind: KindDemandAppend, DemandAppend: &DemandAppend{Lines: 1, Chain: "c"}, Run: &Run{N: 1}},
		{Kind: KindNoNewDemands, NoNewDemands: &NoNewDemands{Lines: 1, Run: 1}, Birth: &Birth{Version: "v"}},
	}
	for i, r := range bad {
		if err := DecodeRecord(MarshalRecord(r), new(Record)); err == nil {
			t.Fatalf("record %d must be refused as unshaped", i)
		}
	}
}

// TestStreamFactRecordsRoundTrip — the chain's own two records
// round-trip byte-exact with their payloads whole.
func TestStreamFactRecordsRoundTrip(t *testing.T) {
	for _, rec := range []Record{
		{Kind: KindDemandAppend, DemandAppend: &DemandAppend{Lines: 2, Chain: strings.Repeat("c", 64)}},
		{Kind: KindNoNewDemands, NoNewDemands: &NoNewDemands{Lines: 3, Run: 7}},
	} {
		data := MarshalRecord(rec)
		var back Record
		if err := DecodeRecord(data, &back); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !bytes.Equal(MarshalRecord(back), data) {
			t.Fatalf("round trip must be byte-exact:\n%s", data)
		}
	}
}

// TestBirthRecordCarriesOnlyTheVersion — the birth record the
// machine writes carries the version and nothing else; a birth that
// names an object by address and digest round-trips the same.
func TestBirthRecordCarriesOnlyTheVersion(t *testing.T) {
	data := MarshalRecord(Record{Kind: KindBirth, Birth: &Birth{Version: "0.5.0"}})
	if string(data) != "kind: birth\nbirth:\n  version: 0.5.0\n" {
		t.Fatalf("the birth record carries only the version:\n%q", data)
	}
	old := MarshalRecord(Record{Kind: KindBirth, Birth: &Birth{Addr: "a", Digest: "d", Version: "0.4.0"}})
	var back Record
	if err := DecodeRecord(old, &back); err != nil || back.Birth.Addr != "a" || back.Birth.Digest != "d" {
		t.Fatalf("a pre-0.5.0 birth must still round-trip: %v %+v", err, back.Birth)
	}
}

// objReader — the fold's object reader over a map.
func objReader(store map[string][]byte) func(string) ([]byte, error) {
	return func(addr string) ([]byte, error) {
		data, ok := store[addr]
		if !ok {
			return nil, fmt.Errorf("missing object %s", addr)
		}
		return data, nil
	}
}

func strp(s string) *string { return &s }

func TestFold(t *testing.T) {
	store := map[string][]byte{}
	put := func(b doc.Behavior) BehaviorOp {
		data := doc.MarshalBehavior(b)
		addr := fmt.Sprintf("%064d", len(store))
		store[addr] = data
		return BehaviorOp{ID: b.ID, Addr: addr}
	}
	one := put(doc.Behavior{ID: "a/one", Name: "One", Rows: []doc.Row{{Run: doc.Cmd{Line: "x"}}}})
	two := put(doc.Behavior{ID: "b/two", Name: "Two"})
	records := []Record{
		{Kind: KindBirth, Birth: &Birth{Addr: "w", Digest: "wd"}},
		{Kind: KindDemandAppend, DemandAppend: &DemandAppend{Lines: 2, Chain: "c1"}},
		{Kind: KindSubmission, Submission: &Submission{CorpusVersion: 1, Build: strp("make"), DocAddr: "d1", Added: []BehaviorOp{one, two}}},
		{Kind: KindRun, Run: &Run{N: 1, Rows: []RowFact{{Key: "a/one/0", Status: StatusGreen, Proof: "p1"}}}},
		{Kind: KindSubmission, Submission: &Submission{CorpusVersion: 2, DocAddr: "d2", Removed: []string{"a/one"}}},
	}
	st, err := Fold(records, objReader(store))
	if err != nil {
		t.Fatalf("fold: %v", err)
	}
	if !st.Born || st.CorpusVersion != 2 || st.Build != "make" || st.PastLines != 2 || st.ChainHead != "c1" {
		t.Fatalf("standing: %+v", st)
	}
	if _, alive := st.Behaviors["a/one"]; alive {
		t.Fatalf("removed behavior must be gone")
	}
	if _, alive := st.Behaviors["b/two"]; !alive {
		t.Fatalf("untouched behavior must stand")
	}
	if len(st.Order) != 1 || st.Order[0] != "b/two" {
		t.Fatalf("order keeps the living only: %v", st.Order)
	}
	if st.RunNumber != 1 || st.Rows["a/one/0"].Proof != "p1" {
		t.Fatalf("run facts: %+v", st.Rows)
	}
}

func TestFoldNamesTheMissingObject(t *testing.T) {
	rec := Record{Kind: KindSubmission, Submission: &Submission{
		CorpusVersion: 1, DocAddr: "d",
		Added: []BehaviorOp{{ID: "a/b", Addr: strings.Repeat("f", 64)}},
	}}
	if _, err := Fold([]Record{rec}, objReader(map[string][]byte{})); err == nil {
		t.Fatal("a missing object is an honest error")
	}
}

func TestDecodeMultiLineRefusalIsOneLine(t *testing.T) {
	err := DecodeRecord([]byte("kind: birth\nbirth:\n    addr: [\n"), new(Record))
	if err == nil || strings.Contains(err.Error(), "\n") {
		t.Fatalf("one line per refusal: %v", err)
	}
}

func TestOneLineHelper(t *testing.T) {
	if got := oneLine(fmt.Errorf("l1\nl2")); got == nil || strings.Contains(got.Error(), "\n") {
		t.Fatalf("first line only: %v", got)
	}
}

func TestDecodeRecordRefusesForeignSpelling(t *testing.T) {
	// Four-space indent decodes strict and shaped — but it is not the
	// machine's own spelling: the round trip catches the forgery.
	padded := []byte("kind: birth\nbirth:\n    addr: ab\n    digest: cd\n")
	if err := DecodeRecord(padded, new(Record)); err == nil {
		t.Fatal("a record that does not round-trip byte-exact must be refused")
	}
}

// TestFoldNamesTheUndecodableObject — an object the journal names
// that does not decode as a behavior fails the fold, and the refusal
// names the behavior, the object's address and what went wrong.
func TestFoldNamesTheUndecodableObject(t *testing.T) {
	addr := strings.Repeat("f", 64)
	rec := Record{Kind: KindSubmission, Submission: &Submission{
		CorpusVersion: 1, DocAddr: "d",
		Added: []BehaviorOp{{ID: "a/b", Addr: addr}},
	}}
	lying := objReader(map[string][]byte{addr: []byte("not a behavior: [\n")})
	_, err := Fold([]Record{rec}, lying)
	if err == nil {
		t.Fatal("an object that does not decode as a behavior must fail the fold")
	}
	for _, want := range []string{"behavior a/b", "object " + addr, "does not decode"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("the refusal must name %q: %v", want, err)
		}
	}
}

// anyString — any string the world may hand the writer: the
// printable, the punctuation the format gives a meaning, the control
// characters and the line separators libraries read apart.
type anyString string

// Generate — a string of up to size+1 runes of the pool, any of them.
func (anyString) Generate(r *rand.Rand, size int) reflect.Value {
	pool := []rune("abzAZ019 _-.:,#|>\"'&*!?%`\\@()[]{}~?" +
		"\t\n\r\x00\x1b\x7f\u00a0\u0085\ufeff\u2028\u2029" + " абв漢字😀")
	out := make([]rune, r.Intn(size+1))
	for i := range out {
		out[i] = pool[r.Intn(len(pool))]
	}
	return reflect.ValueOf(anyString(string(out)))
}

// TestRecordWriterReadsWhatItWrites — the record writer emits only
// what the reader reads: over generated strings in every place a
// record carries one — a refusal's place and fact, a red row's broken
// facts, a lesson's texts, an execution's command and stdout, an
// intent's prose and answer, a note, a question — each record
// marshals and decodes to an equal value.
func TestRecordWriterReadsWhatItWrites(t *testing.T) {
	for _, shape := range []struct {
		name   string
		record func(a, b, c, d, e anyString) Record
	}{
		{"a refusal", func(a, b, c, d, e anyString) Record {
			return Record{Kind: KindRefusal, Refusals: []doc.Refusal{{Where: string(a), Law: "law:candor", Fact: string(b)}}}
		}},
		{"a run with a red row and a lesson", func(a, b, c, d, e anyString) Record {
			return Record{Kind: KindRun, Run: &Run{N: 1,
				Rows:    []RowFact{{Key: string(a), Row: string(b), Status: StatusRed, Exit: 1, Facts: []string{string(c), string(d)}, Proof: string(e)}},
				Lessons: []Lesson{{Reason: string(a), Key: string(b), Facts: []string{string(c)}, RedRow: string(d), GreenRow: string(e), RedRun: 1, GreenRun: 2}}}}
		}},
		{"an execution fact", func(a, b, c, d, e anyString) Record {
			return Record{Kind: KindExecution, Execution: &ExecutionFact{At: 1, Lines: []string{string(a)},
				Run: doc.Cmd{Line: string(b)}, StdoutDigest: string(c), Stdout: string(d), StdoutAddr: string(e)}}
		}},
		{"a submission", func(a, b, c, d, e anyString) Record {
			return Record{Kind: KindSubmission, Submission: &Submission{CorpusVersion: 1, Build: strp(string(a)), DocAddr: string(b),
				Intents: []doc.Intent{{Lines: []string{string(c)}, Outcome: doc.OutcomeAnswer, Prose: string(d), Text: string(e)}},
				Notes:   []doc.Note{{Kind: "work", Text: string(a), Refs: []string{string(b)}}},
				Open:    []doc.OpenOrder{{Demand: string(c), Question: string(d), State: doc.StateDeferred, Reason: string(e)}}}}
		}},
	} {
		t.Run(shape.name, func(t *testing.T) {
			roundTrips := func(a, b, c, d, e anyString) bool {
				want := shape.record(a, b, c, d, e)
				var got Record
				return DecodeRecord(MarshalRecord(want), &got) == nil && reflect.DeepEqual(got, want)
			}
			if err := quick.Check(roundTrips, &quick.Config{MaxCount: 300}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestBirthCarriesTheVersion(t *testing.T) {
	rec := Record{Kind: KindBirth, Birth: &Birth{
		Addr: strings.Repeat("a", 64), Digest: strings.Repeat("b", 64), Version: "9.9.9",
	}}
	var back Record
	if err := DecodeRecord(MarshalRecord(rec), &back); err != nil || back.Birth.Version != "9.9.9" {
		t.Fatalf("the birth's machine version must round-trip: %v %+v", err, back.Birth)
	}
	st, err := Fold([]Record{rec}, objReader(map[string][]byte{}))
	if err != nil || st.BirthVersion != "9.9.9" {
		t.Fatalf("the fold must expose the birth's machine version: %v %+v", err, st)
	}
	// A birth from before the field existed folds with the honest
	// empty origin — the run's own gate, not the fold, refuses the
	// zone that names no machine.
	old := Record{Kind: KindBirth, Birth: &Birth{Addr: "x", Digest: "y"}}
	var backOld Record
	if err := DecodeRecord(MarshalRecord(old), &backOld); err != nil {
		t.Fatalf("the old birth shape must still round-trip: %v", err)
	}
	st, err = Fold([]Record{old}, objReader(map[string][]byte{}))
	if err != nil || st.BirthVersion != "" {
		t.Fatalf("an old birth carries no machine version: %v %+v", err, st)
	}
}

// TestFoldChainsTheStream — the chain's ledger grows link by link,
// the past lines accumulate, and the standing signature holds only
// until the next demand-append clears it. The signature is a run's
// own fact: its number raises the run count, and an older number
// never lowers it.
func TestFoldChainsTheStream(t *testing.T) {
	records := []Record{
		{Kind: KindBirth, Birth: &Birth{Version: "9.9.9"}},
		{Kind: KindDemandAppend, DemandAppend: &DemandAppend{Lines: 2, Chain: "c1"}},
		{Kind: KindNoNewDemands, NoNewDemands: &NoNewDemands{Lines: 2, Run: 3}},
	}
	st, err := Fold(records, objReader(map[string][]byte{}))
	if err != nil {
		t.Fatalf("fold: %v", err)
	}
	if len(st.ChainAppends) != 1 || st.ChainHead != "c1" || st.PastLines != 2 || st.LastNoNewDemands != 3 {
		t.Fatalf("the chain and the signature must stand: %+v", st)
	}
	if st.RunNumber != 3 {
		t.Fatalf("the signing run must have taken its number: run-number %d", st.RunNumber)
	}
	records = append(records, Record{Kind: KindDemandAppend, DemandAppend: &DemandAppend{Lines: 1, Chain: "c2"}})
	st, err = Fold(records, objReader(map[string][]byte{}))
	if err != nil {
		t.Fatalf("fold: %v", err)
	}
	if len(st.ChainAppends) != 2 || st.ChainHead != "c2" || st.PastLines != 3 || st.LastNoNewDemands != 0 {
		t.Fatalf("a demand-append must grow the chain and clear the signature: %+v", st)
	}
	records = append(records, Record{Kind: KindNoNewDemands, NoNewDemands: &NoNewDemands{Lines: 3, Run: 1}})
	st, err = Fold(records, objReader(map[string][]byte{}))
	if err != nil {
		t.Fatalf("fold: %v", err)
	}
	if st.RunNumber != 3 {
		t.Fatalf("an older signing run must not lower the run count: run-number %d", st.RunNumber)
	}
}

func TestRefusalRecordRoundTripAndFold(t *testing.T) {
	rec := Record{Kind: KindRefusal, Refusals: []doc.Refusal{
		{Where: "behaviors[0].id", Law: "law:document", Fact: "the id is empty"},
	}}
	var back Record
	if err := DecodeRecord(MarshalRecord(rec), &back); err != nil || len(back.Refusals) != 1 {
		t.Fatalf("the refusal fact must round-trip: %v %+v", err, back.Refusals)
	}
	st, err := Fold([]Record{rec, rec}, objReader(map[string][]byte{}))
	if err != nil || st.Refused != 2 {
		t.Fatalf("the fold must count every refused submission: %v %d", err, st.Refused)
	}
	// A refusal riding another payload is not a shape the machine
	// writes.
	mixed := Record{Kind: KindRefusal, Refusals: rec.Refusals, Run: &Run{N: 1}}
	if err := DecodeRecord(MarshalRecord(mixed), new(Record)); err == nil {
		t.Fatal("a refusal record with a second payload must be refused")
	}
}

// TestApplyCarriersSkipsUnshapelyIntents — the fold's own defense: a
// forged record carrying an outcome outside the six or lines that do
// not parse changes no carrier — the record's bytes stand in the
// journal, the standing stays honest.
func TestApplyCarriersSkipsUnshapelyIntents(t *testing.T) {
	st := &Standing{
		LineOutcomes: map[int]LineOutcome{},
		AskedLines:   map[int]bool{},
		Answers:      map[int]string{},
		Executions:   map[int]doc.Cmd{},
	}
	ApplyCarriers(st, &Submission{CorpusVersion: 2, Intents: []doc.Intent{
		{Lines: []string{"D1"}, Outcome: "sideways", Prose: "p"},
		{Lines: []string{"junk"}, Outcome: doc.OutcomeWork, Prose: "p"},
	}})
	if len(st.LineOutcomes) != 0 {
		t.Fatalf("unshapely intents must carry nothing: %+v", st.LineOutcomes)
	}
}

// TestApplyCarriersCarriesFromIntents — the answer's text and the
// execution's command ride the intent's own fields onto the standing.
func TestApplyCarriersCarriesFromIntents(t *testing.T) {
	st := &Standing{
		LineOutcomes: map[int]LineOutcome{},
		AskedLines:   map[int]bool{},
		Answers:      map[int]string{},
		Executions:   map[int]doc.Cmd{},
	}
	ApplyCarriers(st, &Submission{CorpusVersion: 2, Intents: []doc.Intent{
		{Lines: []string{"D3"}, Outcome: doc.OutcomeAnswer, Prose: "the ask retold", Text: "the answer itself"},
		{Lines: []string{"D4"}, Outcome: doc.OutcomeExecute, Prose: "the ask retold", Run: doc.Cmd{Line: "./tool"}},
		{Lines: []string{"D5"}, Outcome: doc.OutcomeWork, Prose: "the ask retold"},
	}})
	if st.Answers[3] != "the answer itself" || st.LineOutcomes[3].Outcome != doc.OutcomeAnswer {
		t.Fatalf("the answer's text must ride its intent: %+v", st)
	}
	if st.Executions[4].Line != "./tool" || st.LineOutcomes[4].Outcome != doc.OutcomeExecute {
		t.Fatalf("the execution's command must ride its intent: %+v", st)
	}
	if _, carried := st.Answers[5]; carried {
		t.Fatalf("a work intent carries no answer: %+v", st)
	}
}

// TestNewOrderBirthSizeIsTheStreams — a new pair's birth size is the
// machine's fact: the stamp writes the stream's size the submission
// leaves whatever the document spelled, and a repeated pair answers
// with its standing size whatever the relisting spelled.
func TestNewOrderBirthSizeIsTheStreams(t *testing.T) {
	pair := doc.OpenOrder{Demand: "D1", Question: "which color", State: doc.StateAwaiting, OpenedAtLines: -5}
	asked := map[int]bool{}
	stamped := StampOpen([]doc.OpenOrder{pair}, nil, 7, asked)
	if len(stamped) != 1 || stamped[0].OpenedAtLines != 7 {
		t.Fatalf("a new pair must take the stream's size: %+v", stamped)
	}
	if !asked[1] {
		t.Fatal("the pair's line must join the asked lines")
	}
	standing := []doc.OpenOrder{{Demand: "D1", Question: "which color", State: doc.StateAwaiting, OpenedAtLines: 7}}
	pair.OpenedAtLines = 99
	stamped = StampOpen([]doc.OpenOrder{pair}, standing, 9, asked)
	if len(stamped) != 1 || stamped[0].OpenedAtLines != 7 {
		t.Fatalf("a repeated pair must keep its standing size: %+v", stamped)
	}
}

// TestFoldKeepsTheRecordedBirthSize — the replay reads a new pair's
// birth size off its own record, the machine's fact written at the
// acceptance: the words' record that follows the submission moves the
// stream's size, never the order's; a relisted pair keeps the
// standing one.
func TestFoldKeepsTheRecordedBirthSize(t *testing.T) {
	born := doc.OpenOrder{Demand: "D2", Question: "which color", State: doc.StateAwaiting, OpenedAtLines: 2}
	relisted := born
	relisted.OpenedAtLines = 1
	records := []Record{
		{Kind: KindBirth, Birth: &Birth{Addr: "w", Digest: "wd"}},
		{Kind: KindSubmission, Submission: &Submission{CorpusVersion: 1, DocAddr: "d1", Open: []doc.OpenOrder{born}}},
		{Kind: KindDemandAppend, DemandAppend: &DemandAppend{Lines: 2, Chain: "c1"}},
		{Kind: KindSubmission, Submission: &Submission{CorpusVersion: 2, DocAddr: "d2", Open: []doc.OpenOrder{relisted}}},
	}
	st, err := Fold(records, objReader(map[string][]byte{}))
	if err != nil {
		t.Fatalf("fold: %v", err)
	}
	if len(st.Registry.Open) != 1 || st.Registry.Open[0].OpenedAtLines != 2 {
		t.Fatalf("the birth size must stand as the machine wrote it: %+v", st.Registry.Open)
	}
}
