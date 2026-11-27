package age

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// FilterOption is a choice in an age filter dropdown. Value is a spec accepted
// by Matches.
type FilterOption struct {
	Value string
	Label string
}

// FilterOptions are the age ranges offered for filtering tasks by created or
// modified date.
var FilterOptions = []FilterOption{
	{"<=0", "Today"},
	{"<=7", "Last 7 days"},
	{"<=30", "Last 30 days"},
	{">7", "Older than 7 days"},
	{">30", "Older than 30 days"},
	{">90", "Older than 90 days"},
	{">365", "Older than 1 year"},
}

// Matches reports whether date is within the age range given by spec. A spec
// is "<=N", matching dates at most N days before now's local date (including
// future dates), or ">N", matching dates more than N days before it. Matches
// returns false if date is not YYYY-MM-DD or spec is not one of these forms.
func Matches(date, spec string, now time.Time) bool {
	op, limit, ok := parseSpec(spec)
	if !ok {
		return false
	}
	days, ok := daysSince(date, now)
	if !ok {
		return false
	}
	if op == "<=" {
		return days <= limit
	}
	return days > limit
}

// DescribeFilter returns the dropdown label for spec, such as "Older than 30
// days". A spec not in FilterOptions is described from its operator and day
// count, and an invalid spec is returned unchanged.
func DescribeFilter(spec string) string {
	for _, opt := range FilterOptions {
		if opt.Value == spec {
			return opt.Label
		}
	}
	op, limit, ok := parseSpec(spec)
	if !ok {
		return spec
	}
	if op == "<=" {
		return fmt.Sprintf("Last %d days", limit)
	}
	return fmt.Sprintf("Older than %d days", limit)
}

func parseSpec(spec string) (string, int, bool) {
	for _, op := range []string{"<=", ">"} {
		rest, found := strings.CutPrefix(spec, op)
		if !found {
			continue
		}
		limit, err := strconv.Atoi(rest)
		if err != nil || limit < 0 {
			return "", 0, false
		}
		return op, limit, true
	}
	return "", 0, false
}
