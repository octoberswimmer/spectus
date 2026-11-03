// Package age formats the time elapsed since a task's YYYY-MM-DD dates.
package age

import (
	"fmt"
	"strings"
	"time"
)

const dateLayout = "2006-01-02"

// Levels group an age by how recently a date occurred.
const (
	LevelFresh = "fresh" // at most freshDays days ago, or in the future
	LevelAging = "aging" // at most agingDays days ago
	LevelStale = "stale" // more than agingDays days ago
)

const (
	freshDays = 7
	agingDays = 30
	sleepDays = 30
)

// Label returns the whole calendar days between date and now's local date as
// "today", "3d ago", "2w ago", "5mo ago", or "1y ago". A date after now gives
// "in 3d". A date that is not YYYY-MM-DD is returned unchanged, and an empty
// date returns "".
func Label(date string, now time.Time) string {
	days, ok := daysSince(date, now)
	if !ok {
		return date
	}
	switch {
	case days == 0:
		return "today"
	case days < 0:
		return "in " + compact(-days)
	}
	return compact(days) + " ago"
}

// Level returns the LevelFresh, LevelAging, or LevelStale group of date, or ""
// for a date that is not YYYY-MM-DD.
func Level(date string, now time.Time) string {
	days, ok := daysSince(date, now)
	switch {
	case !ok:
		return ""
	case days <= freshDays:
		return LevelFresh
	case days <= agingDays:
		return LevelAging
	}
	return LevelStale
}

// SleepingUntil returns the earliest of dueDates if it is more than sleepDays
// days after now, and "" otherwise. Dates that are not YYYY-MM-DD are ignored.
func SleepingUntil(dueDates []string, now time.Time) string {
	earliest := ""
	earliestDays := 0
	for _, date := range dueDates {
		days, ok := daysSince(date, now)
		if !ok {
			continue
		}
		if earliest == "" || days > earliestDays {
			earliest, earliestDays = date, days
		}
	}
	if earliestDays < -sleepDays {
		return earliest
	}
	return ""
}

// daysSince returns the calendar days from date to now's local date, negative
// for a future date. It reports false if date is not YYYY-MM-DD.
func daysSince(date string, now time.Time) (int, bool) {
	then, err := time.Parse(dateLayout, date)
	if err != nil {
		return 0, false
	}
	// Both values are midnight UTC, so the difference is an exact number of
	// days even when now's time zone has a daylight saving change.
	today, err := time.Parse(dateLayout, now.Format(dateLayout))
	if err != nil {
		return 0, false
	}
	return int(today.Sub(then).Hours() / 24), true
}

// Summary returns a line for each non-empty date giving its age and exact
// date, such as "Created 2mo ago (2026-09-01)". A date that Label cannot parse
// appears once, without the parenthesized copy.
func Summary(created, modified string, now time.Time) string {
	var lines []string
	add := func(name, date string) {
		if date == "" {
			return
		}
		label := Label(date, now)
		if label == date {
			lines = append(lines, name+" "+date)
			return
		}
		lines = append(lines, fmt.Sprintf("%s %s (%s)", name, label, date))
	}
	add("Created", created)
	add("Modified", modified)
	return strings.Join(lines, "\n")
}

// UntilNextDay returns the time from now until the next midnight in now's time
// zone.
func UntilNextDay(now time.Time) time.Duration {
	next := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	return next.Sub(now)
}

// compact rounds down to the largest unit that keeps the number readable:
// days below two weeks, weeks below 60 days, months below a year.
func compact(days int) string {
	switch {
	case days < 14:
		return fmt.Sprintf("%dd", days)
	case days < 60:
		return fmt.Sprintf("%dw", days/7)
	case days < 365:
		return fmt.Sprintf("%dmo", days/30)
	}
	return fmt.Sprintf("%dy", days/365)
}
