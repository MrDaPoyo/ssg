package main

import (
	"html/template"
	"os"
	"path/filepath"
	"strings"
)

var FuncMap = template.FuncMap{
	"funcHere": nil, // todo
}

// Source: https://stackoverflow.com/a/50581032 (with modifications) | License: CC BY-SA 4.0
func findAndParseTemplates(rootDir string, funcMap template.FuncMap) (*template.Template, error) {
	cleanRoot := filepath.Clean(rootDir)
	pfx := len(cleanRoot) + 1
	root := template.Must(template.New("").Funcs(FuncMap), nil)

	err := filepath.Walk(cleanRoot, func(path string, info os.FileInfo, e1 error) error {
		if !info.IsDir() && strings.HasSuffix(path, ".html") {
			if e1 != nil {
				return e1
			}

			b, e2 := os.ReadFile(path)
			if e2 != nil {
				return e2
			}

			name := path[pfx:]
			t := root.New(name).Funcs(funcMap)
			_, e2 = t.Parse(string(b))
			if e2 != nil {
				return e2
			}
		}

		return nil
	})

	return root, err
}
