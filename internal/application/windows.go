// SPDX-License-Identifier: MIT

package application

// The zone's two windowed pages: trace.md and knowledge.md. A window
// carries at most pageWindow bytes — the newest whole blocks that fit,
// behind a pointer to the ledger when earlier entries stand there; a
// ledger carries everything: trace-all.md, one block a stream line;
// knowledge-all.md, every note and every lesson. Neither head carries
// the run number: a page nothing moved is never rewritten.

import (
	"bytes"
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/neurophant/punchtape/internal/domain/doc"
	"github.com/neurophant/punchtape/internal/domain/fprint"
	"github.com/neurophant/punchtape/internal/domain/journal"
	"github.com/neurophant/punchtape/internal/domain/zone"
)

// pageWindow — the bytes a window page may carry, its head and its
// pointer included.
const pageWindow = 32_000

// The heads of the four pages: a window's names the page, a ledger's
// names the whole it carries.
const (
	traceHead        = "# punchtape trace\n\n"
	traceAllHead     = "# punchtape trace — the whole stream\n\n"
	knowledgeHead    = "# punchtape knowledge\n\n"
	knowledgeAllHead = "# punchtape knowledge — every note and lesson\n\n"
)

// noKnowledge — the knowledge's one line while no note and no lesson
// stands.
const noKnowledge = "no notes yet\n"

// windowed — the newest whole blocks that fit the page's byte limit
// under the head, oldest shown first; the newest block stands even when
// it alone exceeds the limit — a page never opens empty. pointer spells
// the line that names the hidden blocks: its bytes are the page's too.
func windowed(head string, blocks []string, limit int, pointer func(hidden int) string) (shown []string, hidden int) {
	room := limit - len(head)
	used := 0
	first := len(blocks)
	for first > 0 {
		size := len(blocks[first-1])
		over := used+size > room
		// A block taken here would hide the ones before it: the pointer
		// naming them stands on the page as well. A pointer only shrinks
		// as more blocks join, so the page never grows past the limit.
		if earlier := first - 1; earlier > 0 {
			over = used+size+len(pointer(earlier)) > room
		}
		if over && first < len(blocks) {
			break
		}
		used += size
		first--
	}
	return blocks[first:], first
}

// writeTrace — the stream's showcase on its two pages: the ledger
// written whole, the window over it. The count of the lines the window
// shows is the render's own.
func (m *machine) writeTrace(corpus doc.Document) error {
	ledger, page, shown := m.tracePages(corpus)
	m.traceShown = shown
	if err := m.writeIfChanged(filepath.Join(m.zoneDir, zone.TraceAllFile), ledger); err != nil {
		return err
	}
	return m.writeIfChanged(filepath.Join(m.zoneDir, zone.TraceFile), page)
}

// tracePages — the trace's ledger, its window and the count of the
// lines the window shows.
func (m *machine) tracePages(corpus doc.Document) (ledger, page []byte, shown int) {
	blocks := m.traceBlocks(corpus)
	shownBlocks, hidden := windowed(traceHead, blocks, pageWindow, tracePointer)
	ledger = []byte(traceAllHead + strings.Join(blocks, ""))
	page = []byte(traceHead + tracePointer(hidden) + strings.Join(shownBlocks, ""))
	return ledger, page, len(shownBlocks)
}

// tracePointer — the window's line to its ledger: empty while every
// line of the stream stands on the window.
func tracePointer(hidden int) string {
	if hidden == 0 {
		return ""
	}
	return fmt.Sprintf("… and %d earlier lines — see %s\n", hidden, zone.Path(zone.TraceAllFile))
}

// traceBlocks — the meaning's own showcase, one block a stream line,
// the block opening with the line's own key: the line's text, its
// declared outcome and the retelling beside each other, then the
// carrier, the requirements, the behaviors with their claims and the
// proof rows with their standings. Nothing is judged here; everything
// is placed for the eye.
func (m *machine) traceBlocks(corpus doc.Document) []string {
	reqSpan := map[int][]string{}
	for _, id := range m.standing.Registry.Order {
		if nums, err := doc.ParseRanges(m.standing.Registry.Requirements[id].Lines); err == nil {
			for _, n := range nums {
				reqSpan[n] = append(reqSpan[n], id)
			}
		}
	}
	behaviorsOf := func(reqID string) []doc.Behavior {
		var out []doc.Behavior
		for _, beh := range corpus.Behaviors {
			for _, cover := range beh.Covers {
				if cover == reqID {
					out = append(out, beh)
					break
				}
			}
		}
		return out
	}
	blocks := make([]string, 0, len(m.universe))
	for n := 1; n <= len(m.universe); n++ {
		blocks = append(blocks, m.traceBlock(n, reqSpan[n], behaviorsOf))
	}
	return blocks
}

// traceBlock — one stream line's block. Under the intent stands
// exactly one branch: a work or describe line its requirements, each
// with the behaviors that cover it; a mark line its marker's reason; an
// answer line its text; an execute line the last execution; an ask line
// the order riding it — and the pending mark while nothing carries it.
func (m *machine) traceBlock(n int, reqs []string, behaviorsOf func(string) []doc.Behavior) string {
	var b strings.Builder
	fmt.Fprintf(&b, "D%d «%s»\n", n, m.universe[n-1])
	lo, ok := m.standing.LineOutcomes[n]
	if !ok {
		fmt.Fprintf(&b, "├─ no intent — unresolved (no outcome)\n")
		return b.String()
	}
	fmt.Fprintf(&b, "├─ intent: %s — «%s»\n", lo.Outcome, lo.Prose)
	switch lo.Outcome {
	case doc.OutcomeWork, doc.OutcomeDescribe:
		if len(reqs) == 0 {
			fmt.Fprintf(&b, "│  └─ (%s pending)\n", lo.Outcome)
			break
		}
		for _, id := range reqs {
			fmt.Fprintf(&b, "│  └─ %s (span %s)\n", id, strings.Join(m.standing.Registry.Requirements[id].Lines, ", "))
			for _, beh := range behaviorsOf(id) {
				fmt.Fprintf(&b, "│     └─ %s (covers %s)\n", beh.ID, id)
				fmt.Fprintf(&b, "│        claims: %s\n", strings.Join(beh.Claims, ", "))
				for i, row := range beh.Rows {
					if doc.Pinned(row.Expect) {
						fmt.Fprintf(&b, "│        row %d PROOF: %s → %s\n", i, commandOf(row.Run), m.rowStatus(beh.ID, i, beh))
					}
				}
			}
		}
	case doc.OutcomeMark:
		fmt.Fprintf(&b, "│  └─ marker (reason: %s)\n", m.markerReasonOf(n))
	case doc.OutcomeAnswer:
		// The answer's text stood at the declaration and rides the
		// line forever — it cannot be absent.
		fmt.Fprintf(&b, "│  └─ answer: %s\n", m.standing.Answers[n])
	case doc.OutcomeExecute:
		if e := m.standing.LastExecution; e != nil && slices.Contains(e.Lines, doc.DemandID(n)) {
			fmt.Fprintf(&b, "│  └─ execution (last): exit %d — %s\n", e.Exit, fprint.ShortDigest(e.StdoutDigest))
			break
		}
		fmt.Fprintf(&b, "│  └─ (execute pending)\n")
	case doc.OutcomeAsk:
		if order, state := m.orderOn(n); state != "" {
			fmt.Fprintf(&b, "│  └─ order (%s): %s\n", state, order.Question)
			break
		}
		fmt.Fprintf(&b, "│  └─ (ask pending)\n")
	}
	return b.String()
}

// writeKnowledge — the notes and the lessons on their two pages: the
// ledger written whole, the window over it. The counts of the notes and
// the lessons the window shows are the render's own.
func (m *machine) writeKnowledge() error {
	ledger, page, notes, lessons := m.knowledgePages()
	m.notesShown, m.lessonsShown = notes, lessons
	if err := m.writeIfChanged(filepath.Join(m.zoneDir, zone.KnowledgeAllFile), ledger); err != nil {
		return err
	}
	return m.writeIfChanged(filepath.Join(m.zoneDir, zone.KnowledgeFile), page)
}

// knowledgePages — the knowledge's ledger, its window and the counts
// of the notes and the lessons the window shows.
func (m *machine) knowledgePages() (ledger, page []byte, notes, lessons int) {
	entries := m.knowledgeEntries()
	ledger = knowledgeLedger(entries)
	page, notes, lessons = knowledgeWindow(entries)
	return ledger, page, notes, lessons
}

// knowledgeEntry — one arrival of the knowledge: a note's line or a
// lesson's block — the bytes the window prices it by.
type knowledgeEntry struct {
	block  string
	lesson *journal.Lesson // stands for a lesson; nil for a note
}

// knowledgeEntries — the knowledge in the order it arrived, read from
// the journal's own records: a submission record yields its notes, one
// line each, numbered by arrival; a run record yields its lessons, one
// block each. The order is the true one — a lesson stands between the
// notes it arrived after.
func (m *machine) knowledgeEntries() []knowledgeEntry {
	var entries []knowledgeEntry
	notes := 0
	for _, rec := range m.records {
		switch {
		case rec.Kind == journal.KindSubmission && rec.Submission != nil:
			for _, note := range rec.Submission.Notes {
				notes++
				entries = append(entries, knowledgeEntry{block: noteLine(notes, note)})
			}
		case rec.Kind == journal.KindRun && rec.Run != nil:
			for _, lesson := range rec.Run.Lessons {
				entries = append(entries, knowledgeEntry{block: lessonBlock(lesson), lesson: &lesson})
			}
		}
	}
	return entries
}

// noteLine — a note as the page's one line: its number, its kind, its
// references sorted beside it, its text.
func noteLine(num int, note doc.Note) string {
	if len(note.Refs) == 0 {
		return fmt.Sprintf("- [n%d] (%s) %s\n", num, note.Kind, note.Text)
	}
	refs := append([]string(nil), note.Refs...)
	sort.Strings(refs)
	return fmt.Sprintf("- [n%d] (%s; refs: %s) %s\n", num, note.Kind, strings.Join(refs, ", "), note.Text)
}

// lessonBlock — a lesson as the window prices it: under a heading of
// its own, though the page groups the lessons of one reason together —
// the price is the most the lesson can cost.
func lessonBlock(l journal.Lesson) string {
	return fmt.Sprintf("## lesson: %s\n\n%s", l.Reason, lessonEntry(l))
}

// lessonEntry — one lesson under its reason's heading: its row, its
// two runs, the row's bytes before and after.
func lessonEntry(l journal.Lesson) string {
	return fmt.Sprintf("- %s: runs %d→%d\n  before:\n%s\n  after:\n%s\n",
		l.Key, l.RedRun, l.GreenRun, indented(l.RedRow), indented(l.GreenRow))
}

// writeLessonsGrouped — the lessons under headings of their reasons,
// the reasons in sorted order, each lesson one entry.
func writeLessonsGrouped(b *bytes.Buffer, lessons []journal.Lesson) {
	byReason := map[string][]journal.Lesson{}
	var reasons []string
	for _, l := range lessons {
		if _, seen := byReason[l.Reason]; !seen {
			reasons = append(reasons, l.Reason)
		}
		byReason[l.Reason] = append(byReason[l.Reason], l)
	}
	sort.Strings(reasons)
	for _, reason := range reasons {
		gap(b)
		fmt.Fprintf(b, "## lesson: %s\n", reason)
		for _, l := range byReason[reason] {
			b.WriteString(lessonEntry(l))
		}
	}
}

// lessonsOf — the lessons among the entries, in their order.
func lessonsOf(entries []knowledgeEntry) []journal.Lesson {
	var lessons []journal.Lesson
	for _, e := range entries {
		if e.lesson != nil {
			lessons = append(lessons, *e.lesson)
		}
	}
	return lessons
}

// knowledgeLedger — every note as its line, then every lesson grouped
// by its reason.
func knowledgeLedger(entries []knowledgeEntry) []byte {
	var b bytes.Buffer
	b.WriteString(knowledgeAllHead)
	if len(entries) == 0 {
		b.WriteString(noKnowledge)
		return b.Bytes()
	}
	for _, e := range entries {
		if e.lesson == nil {
			b.WriteString(e.block)
		}
	}
	writeLessonsGrouped(&b, lessonsOf(entries))
	return b.Bytes()
}

// knowledgeWindow — the newest entries that fit, the notes as lines
// then the lessons grouped by their reason; the pointer before them
// names the earlier notes and the earlier lessons apart.
func knowledgeWindow(entries []knowledgeEntry) (page []byte, notes, lessons int) {
	var b bytes.Buffer
	b.WriteString(knowledgeHead)
	if len(entries) == 0 {
		b.WriteString(noKnowledge)
		return b.Bytes(), 0, 0
	}
	blocks := make([]string, len(entries))
	lessonsBefore := make([]int, len(entries)+1)
	for i, e := range entries {
		blocks[i] = e.block
		lessonsBefore[i+1] = lessonsBefore[i]
		if e.lesson != nil {
			lessonsBefore[i+1]++
		}
	}
	pointer := func(hidden int) string {
		earlier := lessonsBefore[hidden]
		return fmt.Sprintf("… and %d earlier notes and %d earlier lessons — see %s\n",
			hidden-earlier, earlier, zone.Path(zone.KnowledgeAllFile))
	}
	shown, hidden := windowed(knowledgeHead, blocks, pageWindow, pointer)
	if hidden > 0 {
		b.WriteString(pointer(hidden))
	}
	var shownLessons []journal.Lesson
	for _, e := range entries[hidden:] {
		if e.lesson == nil {
			b.WriteString(e.block)
			continue
		}
		shownLessons = append(shownLessons, *e.lesson)
	}
	writeLessonsGrouped(&b, shownLessons)
	return b.Bytes(), len(shown) - len(shownLessons), len(shownLessons)
}

// indented — a row's bytes as the lesson's story: every line of the
// row on its own line under the lesson, whole lines while they fit
// the lesson's bound of a hundred bytes. The first line past the
// bound is shown cut only when more than half of it fits; otherwise
// the row ends with the ellipsis on its last whole line — a line is
// never shown as a fragment mostly hidden. The cut falls on a
// letter's edge.
func indented(rowBytes string) string {
	const bound = 100
	lines := strings.Split(strings.TrimSuffix(rowBytes, "\n"), "\n")
	var shown []string
	used, cut := 0, false
	for i, line := range lines {
		ahead := 0
		if i > 0 {
			ahead = 1 // the newline before the line
		}
		if len(line)+ahead <= bound-used {
			shown = append(shown, line)
			used += len(line) + ahead
			continue
		}
		room := bound - used - ahead
		if i > 0 && room*2 <= len(line) {
			cut = true
			break
		}
		for !utf8.ValidString(line[:room]) {
			room--
		}
		shown = append(shown, line[:room])
		cut = true
		break
	}
	for i, line := range shown {
		shown[i] = "    " + line
	}
	if cut {
		shown[len(shown)-1] += "…"
	}
	return strings.Join(shown, "\n")
}
