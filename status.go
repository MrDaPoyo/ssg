package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
)

const STATUS_FILE = "status.txt"
const STATUS_PERM = 0o644

type SetStatusBody struct {
	Status   string `json:"status"`
	Password string `json:"password"`
}

// reads status.txt and if it doesn't exist, it creates an empty status.txt.
func ReadStatus() ([]byte, error) {
	file, err := os.ReadFile(STATUS_FILE)
	if err != nil && errors.Is(err, os.ErrNotExist) {
		os.WriteFile(STATUS_FILE, nil, STATUS_PERM)
		return nil, nil
	}

	return file, err
}

// saves a status to status.txt
func WriteStatus(status []byte) error {
	return os.WriteFile(STATUS_FILE, status, STATUS_PERM)
}

// serves an status and accepts
func ServeStatus(env EnvVars) {
	mux := http.NewServeMux()

	mux.HandleFunc("/status.txt", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			status, err := ReadStatus()
			if err != nil {
				http.Error(w, "500 Whoops!", http.StatusInternalServerError)
				return
			}

			w.Header().Add("Content-Type", "text/plain")
			w.WriteHeader(200)
			w.Write(status)
		case http.MethodPost:
			var data SetStatusBody

			if env.PasswordHash == nil {
				io.WriteString(w, "You need to set a password with -set-password")
			}

			err := json.NewDecoder(r.Body).Decode(&data)
			if err != nil || data.Status == "" || data.Password == "" {
				http.Error(w, "400 Bad request!", http.StatusBadRequest)
				return
			}

			if ValidatePassword(env.PasswordHash, []byte(data.Password)) {
				err := WriteStatus([]byte(data.Status))
				if err == nil {
					w.WriteHeader(http.StatusOK)
					io.WriteString(w, "Status updated!\n")
				} else {
					w.WriteHeader(http.StatusInternalServerError)
					io.WriteString(w, "Something went wrong. :(\n")
				}
			} else {
				w.WriteHeader(http.StatusUnauthorized)
				io.WriteString(w, "Something went wrong. :(\n")
			}
		default:
			http.Error(w, "405 Wrong method: use either GET or POST", http.StatusMethodNotAllowed)
		}
	})
}
