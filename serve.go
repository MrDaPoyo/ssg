package main

import (
	"fmt"
	"net/http"
)

// serves a folder at localhost.
func Serve(root string, port uint) error {
	http.Handle("/", http.FileServer(http.Dir(root)))
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%v", port), nil)
}
