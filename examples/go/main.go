package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func greet(name string) string {
	return "Hello, " + name + "!"
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, greet("DevOps"))
	})
	server := &http.Server{Addr: ":8080", ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
