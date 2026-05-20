package main

import (
	"net/http"
)

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	message := []byte("Hello from cybersecurity Tech Ops")

	w.Write(message)
}

func StartServer() {
	http.HandleFunc("/", HelloHandler)

	http.ListenAndServe(":8080",nil)
}
