package main

import (
	"reflect"
	"testing"
)

func TestParseTerminalColumns_reads_ids_from_the_configuration_line(t *testing.T) {
	config := "**Columns**: 💵 Sold (sold) | 👎No Sale (no-sale)\n\n**Terminal Columns**: sold, no-sale\n\n**Tags**: #bug\n"
	want := map[string]bool{"sold": true, "no-sale": true}
	if got := parseTerminalColumns(config); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestParseTerminalColumns_finds_none_without_the_line(t *testing.T) {
	if got := parseTerminalColumns("**Columns**: 💵 Sold (sold)\n"); len(got) != 0 {
		t.Fatalf("got %v, want none", got)
	}
}

func TestParseTerminalColumns_an_empty_line_does_not_read_the_next_line(t *testing.T) {
	if got := parseTerminalColumns("**Terminal Columns**:\n\n**Tags**: #bug\n"); len(got) != 0 {
		t.Fatalf("got %v, want none", got)
	}
}

func TestFormatTerminalColumns_writes_nothing_without_terminal_columns(t *testing.T) {
	if got := formatTerminalColumns(nil); got != "" {
		t.Fatalf("got %q, want no text", got)
	}
}

func TestFormatTerminalColumns_lists_ids(t *testing.T) {
	got := formatTerminalColumns([]string{"sold", "no-sale"})
	if want := "**Terminal Columns**: sold, no-sale"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
