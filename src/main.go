package main

import (
	"fmt"
	"net/http"
)

const PORT = 3333

func main() {
	mux := http.NewServeMux()

	fmt.Printf("Serving website on http://localhost:%v\n", PORT)
	http.ListenAndServe(fmt.Sprintf(":%v", PORT), mux)
}
