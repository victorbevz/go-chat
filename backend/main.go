package main

import (
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	addr := os.Getenv("SERVER_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	messageStore := &MessageStore{
		nextID: 1,
	}
	roomStore := &RoomStore{
		nextID: 1,
	}
	server := NewServer(messageStore, roomStore)
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           server.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Listening on %s", addr)
	err := httpServer.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}
