package main

import "text/template"

// holds the name of the template (no extension) and also the parsed template, merged with its layout.
type TemplateMap map[string]*template.Template

// loads all templates in a given directory into a map.
func LoadTemplates(dir string) {

}
