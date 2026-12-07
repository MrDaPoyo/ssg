package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

type Friend struct {
	Name string
	URL  url.URL
}
type Friends []Friend

func (fs Friends) FindByName(name string) *Friend {
	for i := range fs {
		friend := fs[i]
		if friend.Name == name {
			return &friend
		}
	}
	return nil
}

// retrieves a status from a given friend/URL and returns the status + http status code.
func (f Friend) Status() (string, int, error) {
	resp, err := http.Get(f.URL.String())
	if err != nil {
		return "", 000, err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Couldn't read %v!!: %s\n", f.URL, err)
		return "", resp.StatusCode, err
	}

	if f.URL.Hostname() == "status.cafe" {
		var res struct {
			Status string `json:"content"`
		}
		json.Unmarshal(bodyBytes, &res)
		return res.Status, resp.StatusCode, nil
	}

	return strings.TrimRight(string(bodyBytes), "\n"), resp.StatusCode, err
}

// reads friends.txt, parses the URLs and returns a slice of em.
func FindFriends() Friends {
	file, err := os.ReadFile(FRIENDS_PATH)
	if err != nil && errors.Is(err, os.ErrNotExist) {
		fmt.Println("Couldn't open your friends.txt list. Please make sure it exists and it's got correct permissions.")
		os.Exit(1)
	}

	var friendURLs Friends
	var lineCounter = 0
	for line := range strings.Lines(string(file)) {
		lineCounter++

		items := strings.Split(line, " ")

		if len(items) <= 1 {
			fmt.Printf("Malformed URL in line %v: Missing name or URL.\n", lineCounter)
			continue
		}

		friendName := items[0]
		friendUrl := strings.TrimSpace(items[1])

		parsedUrl, err := url.Parse(friendUrl)
		if err != nil {
			fmt.Printf("Failed to parse the URL for %s in \"status.txt\".\n", items[0])
			continue
		}

		friendURLs = append(friendURLs, Friend{
			Name: friendName,
			URL:  *parsedUrl,
		})
	}

	return friendURLs
}
