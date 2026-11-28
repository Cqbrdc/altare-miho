package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello from Altare Go runtime!")
	})

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Println("server error:", err)
	}
}