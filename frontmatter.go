package main

import (
	"regexp"
	"strings"
	"time"
)

var frontmatterRx = regexp.MustCompile(`(?m)^---\s*(?:\n|$)([^\-]*?)(?:\n$|---)`)

type Frontmatter struct {
	Title     string ``
	Tags      []string
	CreatedAt time.Time
}

// returns key:value
func parseFrontmatter(input string) map[string]string {
	var parsed = make(map[string]string)

	frontmatter := strings.Trim(frontmatterRx.FindString(input), "---\n") // remove ---
	// I could probably use regex a single time instead of looping
	for line := range strings.Lines(frontmatter) {
		matches := strings.Split(line, ":") // split (but might have a space)

		if len(matches) == 2 {
			matches[1] = strings.TrimSpace(matches[1])
			matches[0] = strings.ToLower(matches[0])

			parsed[matches[0]] = matches[1]
		}
	}

	return parsed
}
