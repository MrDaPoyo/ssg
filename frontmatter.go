package main

import (
	"log"
	"regexp"
	"strings"
	"time"
)

var frontmatterRx = regexp.MustCompile(`(?m)^---\s*(?:\n|$)([^\-]*?)(?:\n$|---)`)

type Frontmatter struct {
	Title     string
	Tags      []string
	CreatedAt time.Time
}

func setValue(f *Frontmatter, key string, value string) {
	switch strings.ToLower(key) {
	case "title":
		f.Title = value
	case "tags":
		f.Tags = strings.Split(value, ",")
	case "timestamp":
		timestamp, err := time.Parse("DD/MM/YY", value)
		if err != nil {
			log.Println("Invalid timestamp")
		}
		f.CreatedAt = timestamp
	}
}

// returns key:value
func parseFrontmatter(input string) Frontmatter {
	var frontmatter Frontmatter

	frontmatterRaw := strings.Trim(frontmatterRx.FindString(input), "---\n") // remove ---
	// I could probably use regex a single time instead of looping
	for line := range strings.Lines(frontmatterRaw) {
		matches := strings.Split(line, ":") // split (but might have a space)

		if len(matches) == 2 {
			key := strings.ToLower(matches[0])
			value := strings.TrimSpace(matches[1])

			setValue(&frontmatter, key, value)
		}
	}

	return frontmatter
}
