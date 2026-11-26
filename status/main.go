package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

const CONF_FILE = ".config/status/config.env" // from home
const CONF_PASS = "PASSWORD"
const CONF_URL = "ENDPOINT"

func main() {
	args := os.Args

	homePath, _ := os.UserHomeDir()
	envPath := path.Join(homePath, CONF_FILE)

	err := godotenv.Load(envPath)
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
		fmt.Println("Can't set an empty status!")
	}
}
