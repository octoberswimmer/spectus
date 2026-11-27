package age

import (
	"testing"
	"time"
)

func TestMatches_compares_whole_days_since_date_with_the_spec_limit(t *testing.T) {
	now := time.Date(2026, 11, 27, 23, 30, 0, 0, time.UTC)
	tests := []struct {
		date string
		spec string
		want bool
	}{
		{"2026-11-27", "<=0", true},
		{"2026-11-26", "<=0", false},
		{"2026-12-05", "<=0", true},
		{"2026-11-20", "<=7", true},
		{"2026-11-19", "<=7", false},
		{"2026-11-20", ">7", false},
		{"2026-11-19", ">7", true},
		{"2026-10-28", ">30", false},
		{"2026-10-27", ">30", true},
		{"2026-12-05", ">7", false},
		{"2025-11-26", ">365", true},
	}
	for _, tt := range tests {
		if got := Matches(tt.date, tt.spec, now); got != tt.want {
			t.Errorf("Matches(%q, %q) = %v, want %v", tt.date, tt.spec, got, tt.want)
		}
	}
}

func TestMatches_rejects_missing_dates_and_invalid_specs(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		date string
		spec string
	}{
		{"", "<=7"},
		{"", ">7"},
		{"Nov 1", ">7"},
		{"2026-11-01", ""},
		{"2026-11-01", "7"},
		{"2026-11-01", ">=7"},
		{"2026-11-01", ">-1"},
		{"2026-11-01", "<=x"},
	}
	for _, tt := range tests {
		if Matches(tt.date, tt.spec, now) {
			t.Errorf("Matches(%q, %q) = true, want false", tt.date, tt.spec)
		}
	}
}

func TestDescribeFilter_uses_option_labels_and_falls_back_to_the_spec(t *testing.T) {
	tests := []struct {
		spec string
		want string
	}{
		{">30", "Older than 30 days"},
		{"<=0", "Today"},
		{">365", "Older than 1 year"},
		{"<=14", "Last 14 days"},
		{">45", "Older than 45 days"},
		{"bogus", "bogus"},
	}
	for _, tt := range tests {
		if got := DescribeFilter(tt.spec); got != tt.want {
			t.Errorf("DescribeFilter(%q) = %q, want %q", tt.spec, got, tt.want)
		}
	}
}

func TestFilterOptions_are_all_valid_specs(t *testing.T) {
	for _, opt := range FilterOptions {
		if _, _, ok := parseSpec(opt.Value); !ok {
			t.Errorf("FilterOptions value %q is not a valid spec", opt.Value)
		}
	}
}
