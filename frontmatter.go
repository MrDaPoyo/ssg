package main

import (
	"fmt"
	"strings"
	"time"
)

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
		tags := strings.Split(value, ",")
		for _, tag := range tags {
			f.Tags = append(f.Tags, strings.TrimSpace(tag))
		}
	case "timestamp":
		timestamp, err := time.Parse("2-1-2006", value)
		if err != nil {
			fmt.Printf("Invalid timestamp in post '%s': %s\n", f.Title, err)
		} else {
			f.CreatedAt = timestamp
		}
	}
}

// returns key:value
func parseFrontmatter(input string) Frontmatter {
	var frontmatter Frontmatter

	// the frontmatter content is the middle part
	content := strings.SplitN(input, "---\n", 3)

	for line := range strings.Lines(content[1]) {
		matches := strings.SplitN(line, ":", 2) // split (but might have a space)

		if len(matches) == 2 {
			key := strings.ToLower(matches[0])
			value := strings.TrimSpace(matches[1])

			setValue(&frontmatter, key, value)
		}
	}

	return frontmatter
}
