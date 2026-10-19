package notes

import (
	"reflect"
	"testing"
)

func TestParse_dated_list_items_become_notes_newest_first(t *testing.T) {
	got := Parse("- 2026-10-12: Started\n- 2026-10-19: Sent the draft to review\n")
	want := []Note{
		{Date: "2026-10-19", Text: "Sent the draft to review"},
		{Date: "2026-10-12", Text: "Started"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestParse_indented_lines_continue_the_previous_note(t *testing.T) {
	got := Parse("- 2026-10-19: First line\n  second line\n- 2026-10-18: Other")
	want := []Note{
		{Date: "2026-10-19", Text: "First line\nsecond line"},
		{Date: "2026-10-18", Text: "Other"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestParse_undated_text_is_kept_as_one_note_after_dated_notes(t *testing.T) {
	got := Parse("Some older notes\n\n- a bullet without a date\n\n- 2026-10-19: Dated")
	want := []Note{
		{Date: "2026-10-19", Text: "Dated"},
		{Text: "Some older notes\n\n- a bullet without a date"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestParse_empty_section_has_no_notes(t *testing.T) {
	if got := Parse("  \n\n"); got != nil {
		t.Fatalf("expected no notes, got %#v", got)
	}
}

func TestFormat_writes_dated_notes_newest_first_then_undated_text(t *testing.T) {
	got := Format([]Note{
		{Text: "Legacy notes"},
		{Date: "2026-10-12", Text: "Started"},
		{Date: "2026-10-19", Text: "Line one\nline two"},
	})
	want := "- 2026-10-19: Line one\n  line two\n- 2026-10-12: Started\n\nLegacy notes"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFormat_output_parses_back_to_the_same_notes(t *testing.T) {
	original := []Note{
		{Date: "2026-10-19", Text: "Second note today"},
		{Date: "2026-10-19", Text: "First note today"},
		{Date: "2026-10-01", Text: "Multi\nline"},
		{Text: "Legacy\n\nparagraphs"},
	}
	got := Parse(Format(original))
	if !reflect.DeepEqual(got, original) {
		t.Fatalf("got %#v, want %#v", got, original)
	}
}

func TestAdd_places_the_new_note_ahead_of_notes_from_the_same_day(t *testing.T) {
	existing := []Note{
		{Date: "2026-10-19", Text: "Earlier today"},
		{Date: "2026-10-01", Text: "Older"},
	}
	got := Add(existing, "2026-10-19", "  Later today  ")
	want := []Note{
		{Date: "2026-10-19", Text: "Later today"},
		{Date: "2026-10-19", Text: "Earlier today"},
		{Date: "2026-10-01", Text: "Older"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestAdd_ignores_blank_text(t *testing.T) {
	existing := []Note{{Date: "2026-10-01", Text: "Older"}}
	if got := Add(existing, "2026-10-19", "   "); !reflect.DeepEqual(got, existing) {
		t.Fatalf("got %#v, want %#v", got, existing)
	}
}

func TestAdded_returns_notes_missing_from_before(t *testing.T) {
	before := []Note{{Date: "2026-10-01", Text: "Older"}}
	after := []Note{
		{Date: "2026-10-19", Text: "New"},
		{Date: "2026-10-01", Text: "Older"},
		{Date: "2026-10-01", Text: "Older"},
	}
	got := Added(before, after)
	want := []Note{
		{Date: "2026-10-19", Text: "New"},
		{Date: "2026-10-01", Text: "Older"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestCommitMessage_lists_task_title_and_note_text_without_dates(t *testing.T) {
	got := CommitMessage([]TaskNote{
		{TaskTitle: "Acme Corp", Note: Note{Date: "2026-10-19", Text: "Sent the draft to review"}},
		{TaskTitle: "Globex", Note: Note{Date: "2026-10-19", Text: "Fixed the typo"}},
	})
	want := "Acme Corp: Sent the draft to review\n\nGlobex: Fixed the typo"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCommitMessage_omits_the_prefix_for_a_task_without_a_title(t *testing.T) {
	got := CommitMessage([]TaskNote{{Note: Note{Date: "2026-10-19", Text: "Note"}}})
	if got != "Note" {
		t.Fatalf("got %q", got)
	}
}

func TestCommitMessage_skips_blank_notes(t *testing.T) {
	got := CommitMessage([]TaskNote{
		{TaskTitle: "Acme Corp", Note: Note{Date: "2026-10-19", Text: "  "}},
		{TaskTitle: "Globex", Note: Note{Date: "2026-10-19", Text: "Called"}},
	})
	if got != "Globex: Called" {
		t.Fatalf("got %q", got)
	}
}

func TestMerge_keeps_notes_added_locally_and_remotely(t *testing.T) {
	base := []Note{{Date: "2026-10-01", Text: "Base"}}
	local := []Note{{Date: "2026-10-19", Text: "Local"}, {Date: "2026-10-01", Text: "Base"}}
	remote := []Note{{Date: "2026-10-18", Text: "Remote"}, {Date: "2026-10-01", Text: "Base"}}
	got := Merge(base, local, remote)
	want := []Note{
		{Date: "2026-10-19", Text: "Local"},
		{Date: "2026-10-18", Text: "Remote"},
		{Date: "2026-10-01", Text: "Base"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestMerge_applies_local_removals_to_remote(t *testing.T) {
	base := []Note{{Date: "2026-10-02", Text: "Keep"}, {Date: "2026-10-01", Text: "Drop"}}
	local := []Note{{Date: "2026-10-02", Text: "Keep"}}
	remote := []Note{{Date: "2026-10-18", Text: "Remote"}, {Date: "2026-10-02", Text: "Keep"}, {Date: "2026-10-01", Text: "Drop"}}
	got := Merge(base, local, remote)
	want := []Note{
		{Date: "2026-10-18", Text: "Remote"},
		{Date: "2026-10-02", Text: "Keep"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestMerge_does_not_duplicate_a_note_added_on_both_sides(t *testing.T) {
	added := Note{Date: "2026-10-19", Text: "Same"}
	got := Merge(nil, []Note{added}, []Note{added})
	if !reflect.DeepEqual(got, []Note{added}) {
		t.Fatalf("got %#v", got)
	}
}

func TestFormat_existing_undated_notes_are_written_back_unchanged(t *testing.T) {
	existing := []string{
		"Single line",
		"First paragraph\n\nSecond paragraph",
		"- bullet one\n  continued\n- bullet two",
		"Code:\n\n```\n\tindented code\n```",
		"**Bold** and [a link](https://example.com)",
	}
	for _, text := range existing {
		if got := Format(Parse(text)); got != text {
			t.Errorf("got %q, want %q", got, text)
		}
	}
}

func TestAdd_new_note_on_a_task_with_existing_notes_keeps_them_below(t *testing.T) {
	existing := Parse("Old freeform notes\n\nwith two paragraphs")
	got := Format(Add(existing, "2026-10-19", "First dated note"))
	want := "- 2026-10-19: First dated note\n\nOld freeform notes\n\nwith two paragraphs"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if !reflect.DeepEqual(Parse(got), Add(existing, "2026-10-19", "First dated note")) {
		t.Fatalf("formatted notes did not parse back to the same notes: %#v", Parse(got))
	}
}

func TestAdded_existing_undated_notes_are_not_reported_as_added(t *testing.T) {
	before := Parse("Old freeform notes")
	after := Add(before, "2026-10-19", "New")
	got := Added(before, after)
	want := []Note{{Date: "2026-10-19", Text: "New"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}
