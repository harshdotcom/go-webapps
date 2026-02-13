package main

import (
	"fmt"
	"net/http"
	"time"
)

const (
	Port = ":8080"
)

func main() {
	http.HandleFunc("/", DynamicContent)
	http.HandleFunc("/static", DynamicContent)
	// http.HandleFunc("/error", serveError)
	http.ListenAndServe(Port, nil)
}

func DynamicContent(w http.ResponseWriter, r *http.Request) {
	result := "This is the current time" + time.Now().String()
	fmt.Fprintln(w, result)
}

func ServerStatic(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "static.html")
}

func serveError() {
	fmt.Println("There's no way I'll work!")
}
