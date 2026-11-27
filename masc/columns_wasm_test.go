//go:build js && wasm

package main

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

const terminalBoard = `# Kanban Board

## ⚙️ Configuration

**Columns**: 📝 Prospect (prospect) | 💵 Sold (sold) | 👎No Sale (no-sale)

**Terminal Columns**: sold, no-sale

**Categories**: Internal

**Users**: @xn (XN)

**Tags**: #bug

---

## 📝 Prospect

## 💵 Sold

## 👎No Sale

`

func TestParseKanban_marks_listed_columns_terminal(t *testing.T) {
	config, _ := parseKanban(terminalBoard)
	want := []Column{
		{Name: "📝 Prospect", ID: "prospect"},
		{Name: "💵 Sold", ID: "sold", Terminal: true},
		{Name: "👎No Sale", ID: "no-sale", Terminal: true},
	}
	if !reflect.DeepEqual(config.Columns, want) {
		t.Fatalf("got %+v, want %+v", config.Columns, want)
	}
}

func TestGenerateKanbanMarkdown_keeps_terminal_columns_when_saved_and_reloaded(t *testing.T) {
	config, tasks := parseKanban(terminalBoard)
	p := &Program{config: config, tasks: tasks}
	reloaded, _ := parseKanban(p.generateKanbanMarkdown())
	if !reflect.DeepEqual(reloaded.Columns, config.Columns) {
		t.Fatalf("got %+v, want %+v", reloaded.Columns, config.Columns)
	}
}

func TestGenerateKanbanMarkdown_omits_the_line_without_terminal_columns(t *testing.T) {
	config, tasks := parseKanban(strings.Replace(terminalBoard, "**Terminal Columns**: sold, no-sale\n\n", "", 1))
	p := &Program{config: config, tasks: tasks}
	if got := p.generateKanbanMarkdown(); strings.Contains(got, "Terminal Columns") {
		t.Fatalf("expected no terminal columns line in:\n%s", got)
	}
}

func TestUpdateColumn_sets_and_clears_terminal(t *testing.T) {
	p := &Program{config: BoardConfig{Columns: []Column{{Name: "Sold", ID: "sold"}}}}
	p.updateColumn(0, "terminal", "true")
	if !p.config.Columns[0].Terminal {
		t.Fatal("expected the column to be terminal")
	}
	p.updateColumn(0, "terminal", "false")
	if p.config.Columns[0].Terminal {
		t.Fatal("expected the column not to be terminal")
	}
}

func TestTaskAgeClasses_colors_only_active_tasks_in_non_terminal_columns(t *testing.T) {
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	p := &Program{config: BoardConfig{Columns: []Column{
		{Name: "Prospect", ID: "prospect"},
		{Name: "Sold", ID: "sold", Terminal: true},
	}}}
	plain := []string{"task-age"}
	tests := []struct {
		name          string
		task          Task
		sleepingUntil string
		want          []string
	}{
		{"active task", Task{Status: "prospect"}, "", []string{"task-age", "task-age-stale"}},
		{"terminal column", Task{Status: "sold"}, "", plain},
		{"finished task", Task{Status: "prospect", Completed: "2026-01-01"}, "", plain},
		{"sleeping task", Task{Status: "prospect"}, "2027-01-01", plain},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := p.taskAgeClasses(tt.task, "2026-01-01", tt.sleepingUntil, now); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMatchesFilters_filters_by_created_and_modified_age(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	oldUntouched := Task{ID: "a", Created: "2026-08-01"}
	oldRecentlyModified := Task{ID: "b", Created: "2026-08-01", Modified: "2026-11-25"}
	newTask := Task{ID: "c", Created: "2026-11-26"}
	undated := Task{ID: "d"}
	tasks := []Task{oldUntouched, oldRecentlyModified, newTask, undated}

	tests := []struct {
		name    string
		filters []Filter
		want    []string
	}{
		{"created older than 30 days", []Filter{{Type: "created", Value: ">30"}}, []string{"a", "b"}},
		{"created in the last 7 days", []Filter{{Type: "created", Value: "<=7"}}, []string{"c"}},
		{"modified older than 30 days uses created date when unmodified", []Filter{{Type: "modified", Value: ">30"}}, []string{"a"}},
		{"modified in the last 7 days", []Filter{{Type: "modified", Value: "<=7"}}, []string{"b", "c"}},
		{"created and modified filters both apply", []Filter{{Type: "created", Value: ">30"}, {Type: "modified", Value: "<=7"}}, []string{"b"}},
		{"filters of one type match either value", []Filter{{Type: "created", Value: "<=0"}, {Type: "created", Value: ">90"}}, []string{"a", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Program{filters: tt.filters}
			var got []string
			for _, task := range tasks {
				if p.matchesFilters(task, now) {
					got = append(got, task.ID)
				}
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("matched %v, want %v", got, tt.want)
			}
		})
	}
}
