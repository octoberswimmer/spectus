// Package notes parses, formats, and compares the dated notes attached to a
// task.
//
// In markdown, each note is a list item that starts with its date:
//
//   - 2026-10-19: Sent the draft to review
//   - 2026-10-12: Started
//
// Lines after a note that are indented by two spaces continue that note.
// Text in the Notes section that is not part of a dated list item, such as
// notes written before notes were dated, is kept as a single note with an
// empty Date.
package notes

import (
	"regexp"
	"sort"
	"strings"
)

// Note is a single note on a task. Date is YYYY-MM-DD, or empty for text that
// was not entered as a dated note.
type Note struct {
	Date string
	Text string
}

var datedLine = regexp.MustCompile(`^- (\d{4}-\d{2}-\d{2}):[ \t]?(.*)$`)

const continuationIndent = "  "

// Parse reads the body of a task's Notes section and returns the notes in
// reverse chronological order.
func Parse(section string) []Note {
	section = strings.ReplaceAll(section, "\r\n", "\n")
	var result []Note
	var undated []string
	current := -1
	for line := range strings.SplitSeq(section, "\n") {
		if match := datedLine.FindStringSubmatch(line); match != nil {
			result = append(result, Note{Date: match[1], Text: strings.TrimSpace(match[2])})
			current = len(result) - 1
			continue
		}
		if current >= 0 && strings.HasPrefix(line, continuationIndent) {
			result[current].Text += "\n" + strings.TrimRight(strings.TrimPrefix(line, continuationIndent), " \t")
			continue
		}
		current = -1
		undated = append(undated, line)
	}
	for i := range result {
		result[i].Text = strings.TrimSpace(result[i].Text)
	}
	if text := strings.TrimSpace(strings.Join(undated, "\n")); text != "" {
		result = append(result, Note{Text: text})
	}
	return Sort(result)
}

// Format writes notes as the body of a task's Notes section, newest first,
// with undated notes after the dated ones.
func Format(notes []Note) string {
	var dated, undated []string
	for _, note := range Sort(notes) {
		text := strings.TrimSpace(note.Text)
		if text == "" {
			continue
		}
		if note.Date == "" {
			undated = append(undated, text)
			continue
		}
		lines := strings.Split(text, "\n")
		for i := 1; i < len(lines); i++ {
			lines[i] = continuationIndent + lines[i]
		}
		dated = append(dated, "- "+note.Date+": "+strings.Join(lines, "\n"))
	}
	parts := make([]string, 0, 2)
	if len(dated) > 0 {
		parts = append(parts, strings.Join(dated, "\n"))
	}
	if len(undated) > 0 {
		parts = append(parts, strings.Join(undated, "\n\n"))
	}
	return strings.Join(parts, "\n\n")
}

// Sort returns a copy of notes ordered by date, newest first, with undated
// notes last. Notes with the same date keep their relative order.
func Sort(notes []Note) []Note {
	if len(notes) == 0 {
		return nil
	}
	sorted := append([]Note{}, notes...)
	sort.SliceStable(sorted, func(i, j int) bool {
		a, b := sorted[i].Date, sorted[j].Date
		if a == "" || b == "" {
			return a != "" && b == ""
		}
		return a > b
	})
	return sorted
}

// Add returns notes with a new note for date placed ahead of any existing
// notes from the same date. Blank text is ignored.
func Add(notes []Note, date, text string) []Note {
	text = strings.TrimSpace(text)
	if text == "" {
		return notes
	}
	return Sort(append([]Note{{Date: date, Text: text}}, notes...))
}

// Equal reports whether a and b contain the same notes in the same order.
func Equal(a, b []Note) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Added returns the notes in after that are not in before, in the order they
// appear in after. A note whose text was edited counts as added.
func Added(before, after []Note) []Note {
	remaining := counts(before)
	var added []Note
	for _, note := range after {
		if remaining[note] > 0 {
			remaining[note]--
			continue
		}
		added = append(added, note)
	}
	return added
}

// Text returns the text of each note without its date, one note per line.
func Text(notes []Note) string {
	texts := make([]string, 0, len(notes))
	for _, note := range notes {
		texts = append(texts, note.Text)
	}
	return strings.Join(texts, "\n")
}

// TaskNote is a note together with the title of the task it is on.
type TaskNote struct {
	TaskTitle string
	Note      Note
}

// CommitMessage returns each note as "<task title>: <note text>", without its
// date, with a blank line between notes, for use as a default commit message.
func CommitMessage(added []TaskNote) string {
	entries := make([]string, 0, len(added))
	for _, item := range added {
		text := strings.TrimSpace(item.Note.Text)
		if text == "" {
			continue
		}
		if title := strings.TrimSpace(item.TaskTitle); title != "" {
			text = title + ": " + text
		}
		entries = append(entries, text)
	}
	return strings.Join(entries, "\n\n")
}

// Merge performs a 3-way merge of notes. It starts from remote, removes the
// notes that local removed from base, and adds the notes that local added to
// base, so notes added on both sides are kept.
func Merge(base, local, remote []Note) []Note {
	removed := counts(Added(local, base))
	var merged []Note
	for _, note := range remote {
		if removed[note] > 0 {
			removed[note]--
			continue
		}
		merged = append(merged, note)
	}
	alreadyInRemote := counts(remote)
	for _, note := range Added(base, local) {
		if alreadyInRemote[note] > 0 {
			alreadyInRemote[note]--
			continue
		}
		merged = append(merged, note)
	}
	return Sort(merged)
}

func counts(notes []Note) map[Note]int {
	result := make(map[Note]int, len(notes))
	for _, note := range notes {
		result[note]++
	}
	return result
}
