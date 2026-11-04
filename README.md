# PoyoSSG v2.
This repo contains the hybrid SSG powering my personal website.
Licensed under AGPLv3. <3

To run, `go run .`

## Structure:
- `content/` contains the Markdown-written blogposts. 
- `static/` has arbitrary resources (such as images, fonts, etc.) that will be copied into `_dist/static/`, maintaining the original folder structure.
- `templates/` is where the templates for each page in the website are.
- `_dist` is the final output. A folder containing the static website inside. 

## Blogposts.
Blogposts are markdown with a frontmatter formatted as such:

```md
---
title: Cookie dough manufacturing.
timestamp: DD-MM-YY
tags: example,another example,lol
---

# Cookies
blah *blah* **blah**
```

## Configuration.
To set the admin password, run: 

```sh
go run . --set-password "PasswordHere_1234"
```

It will be saved to the `.env`.

## Todo:
- [ ] Per-post password.
- [ ] Layouts.
- [ ] Pages.
    - [ ] Interactive view of my laptop's stickers.
- Posts:
    - [ ] Strangers are my favourite kind of people.
    - [ ] The non-verbal conversation guy.
    - [ ] Missing characters from words.
    - [ ] Linux on a PS3.
    - [ ] Fighting Movistar.
    - [ ] Mozfest.