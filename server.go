package main

import (
	"encoding/json"
	"net/http"
)

// network pointer for server.go
var net *Network

func NetworkAPIHandler(w http.ResponseWriter, r *http.Request) {
	// browser to expect JSON not plaintext
	w.Header().Set("Content-Type", "application/json")
	// convert network into JSON using Marshall
	jsonData, err := json.Marshal(net)
	if err != nil {
		w.Write([]byte("Error formatting data"))
		return
	}
	w.Write(jsonData)
}

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	message := []byte("Hello from cybersecurity Tech Ops")

	w.Write(message)
}

// initiates a server connection
func StartServer(n *Network) {
	net = n

	// register routes
	http.HandleFunc("GET /", HelloHandler)
	http.HandleFunc("GET /api/network", NetworkAPIHandler)

	println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
