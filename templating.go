package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

const baseTemplate = "layout.html"

var ErrExistingTemplate = errors.New("There already is a template with that name!")

// holds the name of the template (no extension) and also the parsed template, merged with its layout.
type TemplateMap map[string]*template.Template

// loads all templates in a given directory into a map.
func LoadTemplates(dir string) (TemplateMap, error) {
	base, err := template.ParseFiles(filepath.Join(dir, baseTemplate))
	if err != nil {
		return nil, err
	}

	files, err := filepath.Glob(filepath.Join(dir, "pages", "*.html"))
	if err != nil {
		return nil, err
	}

	templates := make(TemplateMap)
	for _, file := range files {
		// clone the base for every template so they don't overwrite themselves.
		clone, err := base.Clone()
		if err != nil {
			return nil, err
		}

		// parse the template into the base.
		if _, err := clone.ParseFiles(file); err != nil {
			return nil, err
		}

		// name templates their filename excluding their extension.
		name := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))

		// only append if there's no colliding filenames. Otherwise error.
		if templates[name] == nil {
			templates[name] = clone
		} else {
			return nil, ErrExistingTemplate
		}
	}

	return templates, nil
}

// render and write a template to disk.
func RenderTemplate(t *template.Template, outPath string, data any) error {
	f, err := os.Create(outPath) // file
	if err != nil {
		return err
	}
	defer f.Close()
	return t.Execute(f, data)
}
