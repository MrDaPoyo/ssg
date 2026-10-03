package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path"
)

const CONTENT_DIR = "./content"
const OUTPUT_DIR = "./_dist"
const UNTITLED_POST = "Untitled rambling."

func main() {
	dir, err := os.ReadDir(CONTENT_DIR)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Panic(err)
		}

		fmt.Printf("Your %s folder does not exist yet. Creating one for you... ", CONTENT_DIR)
		err := os.Mkdir("./content", os.ModePerm)
		if err != nil {
			log.Panic(err)
		}
		fmt.Print("Done!\n")

		dir, err = os.ReadDir(CONTENT_DIR)
		if err != nil {
			log.Panic(err) // it's over
		}
	}

	posts, err := loadPosts(dir)
	if err != nil {
		log.Panic(err)
	}

	if len(posts) == 0 {
		fmt.Printf("No posts could be found at %s\n", CONTENT_DIR)
	} else {
		// convert to html
	}
}

type Post struct {
	Frontmatter Frontmatter
	Content     string
}

func loadPosts(dir []os.DirEntry) ([]Post, error) {
	var files []Post
	for _, file := range dir {
		data, err := os.ReadFile(path.Join(CONTENT_DIR, file.Name()))
		if err != nil {
			log.Printf("whoops. something went wrong while attempting to get info from %s: %s\n", file.Name(), err)
		}

		content, frontmatter := splitFrontmatter(string(data))
		parsedFrontmatter := parseFrontmatter(frontmatter)

		files = append(files, Post{
			Frontmatter: parsedFrontmatter,
			Content:     content,
		})
	}

	for _, file := range files {
		title := file.Frontmatter.Title
		if title == "" {
			fmt.Printf("Parsed an untitled post\n")
		} else {
			fmt.Printf("Parsed: '%s'\n", file.Frontmatter.Title)
		}
	}

	return files, nil
}
