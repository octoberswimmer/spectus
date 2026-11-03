package main

import (
	"regexp"
	"strings"
)

var terminalColumnsPattern = regexp.MustCompile(`\*\*Terminal Columns\*\*:[ \t]*(.*)`)

// parseTerminalColumns returns the column IDs listed on the
// "**Terminal Columns**: sold, no-sale" line of the kanban configuration.
func parseTerminalColumns(configText string) map[string]bool {
	ids := make(map[string]bool)
	match := terminalColumnsPattern.FindStringSubmatch(configText)
	if match == nil {
		return ids
	}
	for _, id := range strings.Split(match[1], ",") {
		if id = strings.TrimSpace(id); id != "" {
			ids[id] = true
		}
	}
	return ids
}

// formatTerminalColumns returns the configuration line for ids, or "" if there
// are none, so that a board without terminal columns gets no line.
func formatTerminalColumns(ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	return "**Terminal Columns**: " + strings.Join(ids, ", ")
}
