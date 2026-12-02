package main

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
)

// fetches a friend's status and renders it as a single line.
func statusLine(f Friend) string {
	status, code, err := f.Status()
	switch {
	case err != nil:
		return fmt.Sprintf("Couldn't grab %s's status: %v", f.Name, err)
	case code == http.StatusOK:
		return fmt.Sprintf("[%s]: %s", f.Name, status)
	default:
		return fmt.Sprintf("[%s - %v]: %s", f.Name, code, status)
	}
}

// detached half of the non-blocking status view.
// prints a placeholder line and exits immediately, allowing the shell prompt to show up.
// it draws the status once it's retrieved.
//
//	ESC 7      DECSC - save cursor (sitting at the shell prompt)
//	ESC[1A     move up one line, onto the placeholder
//	\r         back to column 0
//	ESC[2K     clear the whole line
//	<line>     the real status
//	ESC 8      DECRC - restore the cursor to the prompt
func runBgStatus(name, rawURL string) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		os.Exit(1) // the parent already parsed this URL successfully
	}

	line := statusLine(Friend{Name: name, URL: *parsedURL})

	fmt.Printf("\x1b7\x1b[1A\r\x1b[2K%s\x1b8", line)
}

// reports whether stdout is an interactive terminal or a pipe/redirect, where ANSI redraws wouldn't work.
func stdoutIsTTY() bool {
	fi, err := os.Stdout.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
