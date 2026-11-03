package age

import (
	"testing"
	"time"
)

func TestLabel_formats_elapsed_days_in_the_largest_readable_unit(t *testing.T) {
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		date string
		want string
	}{
		{"2026-11-03", "today"},
		{"2026-11-02", "1d ago"},
		{"2026-10-21", "13d ago"},
		{"2026-10-20", "2w ago"},
		{"2026-09-05", "8w ago"},
		{"2026-09-04", "2mo ago"},
		{"2025-11-04", "12mo ago"},
		{"2025-11-03", "1y ago"},
		{"2023-11-03", "3y ago"},
	}
	for _, tt := range tests {
		if got := Label(tt.date, now); got != tt.want {
			t.Errorf("Label(%q) = %q, want %q", tt.date, got, tt.want)
		}
	}
}

func TestLabel_future_dates_count_days_until_the_date(t *testing.T) {
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	if got := Label("2026-11-06", now); got != "in 3d" {
		t.Fatalf("got %q, want %q", got, "in 3d")
	}
}

func TestLabel_returns_text_that_is_not_a_date_unchanged(t *testing.T) {
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	for _, date := range []string{"", "2026", "2026-13-45", "2026-1-5"} {
		if got := Label(date, now); got != date {
			t.Errorf("Label(%q) = %q, want it unchanged", date, got)
		}
	}
}

func TestLabel_uses_the_calendar_date_in_the_time_zone_of_now(t *testing.T) {
	zone := time.FixedZone("UTC-8", -8*60*60)
	// 23:30 on Nov 3 in this zone is already Nov 4 in UTC.
	now := time.Date(2026, 11, 3, 23, 30, 0, 0, zone)
	if got := Label("2026-11-03", now); got != "today" {
		t.Fatalf("got %q, want %q", got, "today")
	}
}

func TestLevel_groups_dates_by_days_elapsed(t *testing.T) {
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		date string
		want string
	}{
		{"2026-11-10", LevelFresh},
		{"2026-11-03", LevelFresh},
		{"2026-10-27", LevelFresh},
		{"2026-10-26", LevelAging},
		{"2026-10-04", LevelAging},
		{"2026-10-03", LevelStale},
		{"2020-01-01", LevelStale},
		{"", ""},
		{"2026", ""},
	}
	for _, tt := range tests {
		if got := Level(tt.date, now); got != tt.want {
			t.Errorf("Level(%q) = %q, want %q", tt.date, got, tt.want)
		}
	}
}

func TestSleepingUntil_returns_the_earliest_date_more_than_30_days_away(t *testing.T) {
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		due  []string
		want string
	}{
		{"no dates", nil, ""},
		{"exactly 30 days away", []string{"2026-12-03"}, ""},
		{"31 days away", []string{"2026-12-04"}, "2026-12-04"},
		{"earliest of several far dates", []string{"2027-03-01", "2026-12-20"}, "2026-12-20"},
		{"a nearer date keeps the card awake", []string{"2027-03-01", "2026-11-04"}, ""},
		{"an overdue date keeps the card awake", []string{"2027-03-01", "2026-10-01"}, ""},
		{"empty and invalid dates are ignored", []string{"", "soon", "2026-12-20"}, "2026-12-20"},
		{"only invalid dates", []string{"", "soon"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SleepingUntil(tt.due, now); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSummary_lists_each_age_with_its_exact_date(t *testing.T) {
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	got := Summary("2026-09-01", "2026-10-30", now)
	want := "Created 2mo ago (2026-09-01)\nModified 4d ago (2026-10-30)"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSummary_omits_empty_dates(t *testing.T) {
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	if got, want := Summary("2026-11-03", "", now), "Created today (2026-11-03)"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := Summary("", "", now); got != "" {
		t.Fatalf("got %q, want no text", got)
	}
}

func TestSummary_shows_text_that_is_not_a_date_once(t *testing.T) {
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	if got, want := Summary("2026", "", now), "Created 2026"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestUntilNextDay_returns_the_time_until_local_midnight(t *testing.T) {
	now := time.Date(2026, 11, 3, 23, 30, 0, 0, time.UTC)
	if got := UntilNextDay(now); got != 30*time.Minute {
		t.Fatalf("got %v, want 30m", got)
	}
}

func TestUntilNextDay_includes_the_extra_hour_when_clocks_go_back(t *testing.T) {
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skipf("time zone data unavailable: %v", err)
	}
	now := time.Date(2026, 11, 1, 0, 0, 0, 0, zone)
	if got := UntilNextDay(now); got != 25*time.Hour {
		t.Fatalf("got %v, want 25h", got)
	}
}

func TestLabel_counts_whole_days_across_a_daylight_saving_change(t *testing.T) {
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skipf("time zone data unavailable: %v", err)
	}
	// Clocks went back one hour on 2026-11-01, so this span is 49 hours.
	now := time.Date(2026, 11, 2, 0, 0, 0, 0, zone)
	if got := Label("2026-10-31", now); got != "2d ago" {
		t.Fatalf("got %q, want %q", got, "2d ago")
	}
}
