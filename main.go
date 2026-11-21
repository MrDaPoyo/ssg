package main

import (
	"errors"
	"flag"
	"fmt"
	"html/template"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/pkg/browser"
)

const CONTENT_DIR = "./content"
const TEMPLATE_DIR = "./templates"
const POST_TEMPLATE = "post"
const OUTPUT_DIR = "./_dist"
const STATIC_DIR = "./static"
const UNTITLED_POST = "Untitled rambling."

const POSTS_URL_PATH = "posts"
const DEFAULT_PORT = 8080

func main() {
	buildOnlyFlag := flag.Bool("build-only", false, "Generate the static website without loading the admin configuration or starting a server.")
	newPasswordFlag := flag.String("set-password", "", "Sets the admin password and hashes it into the .env.")
	serveFlag := flag.Bool("serve", false, "Serve the generated website at localhost. Set port with --port")
	portFlag := flag.Uint("port", DEFAULT_PORT, "Port to serve the website at. If set, --serve is also assumed to be true.")
	liveFlag := flag.Bool("live", false, "Live preview: serve the website, rebuild on file changes and auto-reload the browser. Implies --serve.")
	flag.Parse()

	if *newPasswordFlag != "" {
		passwordHash := HashPassword([]byte(*newPasswordFlag))

		SaveKeyToEnv(PASSWORD_HASH, string(passwordHash))
		fmt.Printf("Hashed your password. '%s'. DO NOT SHARE IT.\n", passwordHash)

		os.Exit(0)
	}

	if *buildOnlyFlag {
		Build()
		return
	}

	env := LoadEnv()

	if len(env.PasswordHash) == 0 {
		fmt.Println("Please set a password using '--set-password \"<password here>\"'. It'll be hashed and saved into the .env.")
		os.Exit(0)
	}

	live := *liveFlag
	serve := *serveFlag || *portFlag != DEFAULT_PORT || live

	Build()

	if serve {
		var reload *Reloader
		if live {
			reload = NewReloader()
			go Watch([]string{CONTENT_DIR, TEMPLATE_DIR, STATIC_DIR}, func() {
				if err := safeBuild(); err != nil {
					fmt.Printf("! Rebuild failed: %v\n", err)
					return
				}
				fmt.Println("!! Rebuilt. Reloading...")
				reload.Trigger()
			})
			fmt.Println("!! Live preview enabled: watching content, templates and static.")
		}

		url := fmt.Sprintf("http://localhost:%v", *portFlag)
		browser.OpenURL(url)
		fmt.Println("!! Serving website at", url)
		log.Fatal(Serve(OUTPUT_DIR, *portFlag, reload))
	}
}

// safeBuild runs Build, turning panics (bad template, etc.) into errors so the live server survives.
func safeBuild() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	Build()
	return nil
}

// generate the whole website into OUTPUT_DIR.
func Build() {
	srcDir := EnsureDir(CONTENT_DIR, true)
	ClearDir(OUTPUT_DIR)

	staticDir := os.DirFS(STATIC_DIR)
	if staticDir != nil {
		err := os.CopyFS(path.Join(OUTPUT_DIR, STATIC_DIR), staticDir)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				fmt.Println("! Missing a 'static' folder.")
			} else {
				fmt.Println("! Failed to copy the 'static' folder: " + err.Error())
			}
		}
	}

	posts, err := loadPosts(srcDir)
	if err != nil {
		log.Panic(err)
	}

	if len(posts) == 0 {
		fmt.Printf("! No posts were found at %s\n", CONTENT_DIR)
	}

	fmt.Println("!! Website generated! :3 !!")
}

type Post struct {
	Filename    string // only the name, no extension
	Frontmatter Frontmatter
	Content     []byte // markdown
	Html        []byte // html
}

func loadPosts(dir []os.DirEntry) ([]Post, error) {
	var posts []Post
	for _, post := range dir {
		fileName := post.Name()
		data, err := os.ReadFile(path.Join(CONTENT_DIR, fileName))
		if err != nil {
			fmt.Printf("! whoops. something went wrong while attempting to get info from %s: %s\n", post.Name(), err)
		}

		content, frontmatter := splitFrontmatter(string(data))
		parsedFrontmatter := parseFrontmatter(frontmatter)

		title := parsedFrontmatter.Title
		face := RandomFaceAndGesture()
		if title == "" {
			fmt.Printf("%s Parsed an untitled post\n", face)
		} else {
			fmt.Printf("%s Parsed '%s'\n", face, title)
		}

		posts = append(posts, Post{
			Filename:    strings.TrimSuffix(post.Name(), filepath.Ext(post.Name())),
			Frontmatter: parsedFrontmatter,
			Content:     []byte(content),
		})
	}

	// allows templates to access fancy functions (such as a list of posts.)
	funcMap := FuncMap(posts)

	templates, err := LoadTemplates(TEMPLATE_DIR, funcMap)
	if err != nil {
		log.Panic(err)
	}

	// render standalone pages; "post" is just a template for blog posts
	for name, t := range templates {
		if name == "post" {
			continue
		}

		if err := RenderTemplate(t, path.Join(OUTPUT_DIR, name+".html"), nil); err != nil {
			log.Panic(err)
		}
	}

	postsPath := path.Join(OUTPUT_DIR, POSTS_URL_PATH)
	EnsureDir(postsPath, false)

	// render posts
	for _, post := range posts {
		post.Html = mdToHtml(post.Content)
		filenameNoExt := strings.TrimSuffix(post.Filename, filepath.Ext(post.Filename))

		data := struct {
			Post
			Body template.HTML
		}{
			post,
			template.HTML(post.Html),
		}

		// render as html AND save to disk.
		if err := RenderTemplate(templates[POST_TEMPLATE], path.Join(postsPath, filenameNoExt)+".html", data); err != nil {
			log.Panic(err)
		}
	}

	return posts, nil
}
