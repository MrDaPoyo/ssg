# Mein website
This repo contains the SSG powering my personal website, and the `status.txt`-based status server + CLI. It opens the user's browser after generating the site.
Licensed under AGPLv3. <3

![screenshot of the live website](screenshot.png)

## Usage.
- To generate the website, run `go run .`
- To generate AND serve the website, run `go run . --serve`
- To generate AND serve the website at a given port, run either `go run . --serve --port {port here}` or `go run . --port {port here}` directly.
- For a live preview (rebuilds on changes to `content/`, `templates/` and `static/`, and auto-reloads the browser), run `go run . --live`.

## Structure:
- `content/` contains the Markdown-written blogposts. 
- `static/` has arbitrary resources (such as images, fonts, etc.) that will be copied into `_dist/static/`, maintaining the original folder structure.
- `templates/` is where the templates for each page in the website are.
- `_dist` is the final output. A folder containing the static website inside. 

## Container deployment
The `Dockerfile` sanity-checks the build with `go run . --build-only`, compiles a static binary and runs it with `--serve --port 8080` as a non-root user, so the site and the `/status.txt` server are both served by the app. The container needs `PASSWORD_HASH` at runtime (set it as an environment variable or mount a `.env`), and `status.txt` should live on a volume to persist status updates. On Sentinel, sync the CMS source to `~/docker/cms`, then rebuild and recreate just the `poy-site` service:

```sh
cd ~/docker
sudo docker compose up -d --build --wait poy-site
```

If the ingress Caddyfile changed, validate and reload it without restarting the other services:

```sh
sudo docker compose exec -T caddy caddy validate --config /etc/caddy/Caddyfile --adapter caddyfile
sudo docker compose exec -T caddy caddy reload --config /etc/caddy/Caddyfile --adapter caddyfile
```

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

## Todo:
- [ ] Per-post password.
- [x] Layouts.
- [x] Status:
    - [x] Serve.
    - [x] CLI utility.
- [x] Pages.
    - [x] Interactive view of my laptop's stickers.
- Posts:
    - [ ] Strangers are my favourite kind of people.
    - [ ] The non-verbal conversation guy.
    - [ ] Missing characters from words.
    - [ ] Linux on a PS3.
    - [ ] Fighting Movistar.
    - [x] Mozfest.