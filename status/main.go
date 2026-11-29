package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

const CONF_PASS = "PASSWORD"
const CONF_URL = "ENDPOINT"

var HOME_PATH, _ = os.UserHomeDir()
var ENV_PATH = path.Join(HOME_PATH, ".config/status/config.env")
var FRIENDS_PATH = path.Join(HOME_PATH, ".config/status/friends.txt")

func main() {
	args := os.Args

	err := godotenv.Load(ENV_PATH)
	password := os.Getenv(CONF_PASS)
	url := os.Getenv(filepath.Clean(CONF_URL))

	if err != nil || password == "" || url == "" {
		fmt.Println("Missing required env args. Check your config file at \"~/.config/status/config.env\"!")
		fmt.Println(err)
		os.Exit(1)
	}

	if len(args) >= 2 { // args includes the executable
		status := strings.Join(args[1:], " ")

		// trim " if used (cli users are so funky, amiright?)
		status = strings.TrimSuffix(status, "\"")
		status = strings.TrimPrefix(status, "\"")

		fmt.Printf("Update status to: \"%s\"? [Y/n] ", status)

		reader := bufio.NewReader(os.Stdin)
		response, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}

		response = strings.ToLower(strings.TrimSpace(response))

		if response == "y" || response == "yes" || response == "" {
			payload, err := json.Marshal(struct{ Status, Password string }{Status: status, Password: password})
			if err != nil {
				log.Fatal(err)
			}
			req, err := http.NewRequest("POST", url, bytes.NewReader(payload))

			req.Header.Set("Content-Type", "application/json")

			res, err := http.DefaultClient.Do(req)
			if err != nil {
				log.Fatal(err)
			}
			defer res.Body.Close()

			// body, _ := io.ReadAll(res.Body)
			// fmt.Println(res.StatusCode, string(body))

			if res.StatusCode == http.StatusOK {
				fmt.Println("Status updated!")
			} else {
				fmt.Printf("Received status code \"%v\", couldn't update.\n", res.StatusCode)
			}
			return
		} else {
			fmt.Println("Cancelled.")
			return
		}
	} else {
		// ran just "status"
		friends := FindFriends()
		if len(friends) == 0 {
			fmt.Println("Add friends to your status.txt to view their statuses.")
		} else {
			// pick a random friend
			selectedFriend := friends[rand.Intn(len(friends))]
			status, code, err := selectedFriend.Status()
			if err != nil {
				fmt.Printf("Couldn't grab %s's status: %v\n", selectedFriend.Name, err)
			} else {
				if code == http.StatusOK {
					fmt.Printf("[%s]: %s\n", selectedFriend.Name, status)
				} else {
					fmt.Printf("[%s - %v]: %s\n", selectedFriend.Name, code, status)
				}
			}
		}
	}
}
