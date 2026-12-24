package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	store := &MessageStore{
		nextID: 1,
	}
	server := NewServer(store)
	httpServer := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           server.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	err := httpServer.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}
