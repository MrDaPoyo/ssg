# PoyoSSG v2
This repo contains the hybrid SSG powering my personal website.

To run, `go run ./src`

`content/` contains the blogposts. Blogposts are markdown with a frontmatter formatted as such:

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