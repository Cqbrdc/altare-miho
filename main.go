package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	// Altare exposes the app on a primary port via SERVER_PORT.
	// Fall back to PORT for other runtimes, then 8080 locally.
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = os.Getenv("PORT")
	}
	if port == "" {
		port = "8080"
	}

	// Helps diagnose Altare HTTPS/domain binding issues.
	fmt.Printf("PORT=%q SERVER_PORT=%q ALTARE_URL=%q listening on %q\n",
		os.Getenv("PORT"),
		os.Getenv("SERVER_PORT"),
		os.Getenv("ALTARE_URL"),
		port)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello from Altare Go runtime!")
	})

	if err := http.ListenAndServe("0.0.0.0:"+port, nil); err != nil {
		fmt.Println("server error:", err)
	}
}