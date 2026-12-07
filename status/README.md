# Status helper.
Contains the code for the `status` cli utility to set a status. Supports status.cafe (status.cafe/users/{user}/status.json).

## Usage.
- To get your friends' statuses, run `status`
- To set your own status, run `status "message"`. Yap freely!

## Setup:
Symlink the built binary onto your PATH: `ln -s <repo>/status/status ~/.local/bin/status`. Configure `~/.config/status/config.env` with `PASSWORD` and `ENDPOINT` (see `env.example`).

Add your friends' status URLs separated by newlines in `~/.config/status/friends.txt`, and retrieve them using `status`.