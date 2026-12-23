package main

import (
	"log"
	"net/http"
)

func main() {
	store := &MessageStore{
		nextID: 1,
	}
	server := NewServer(store)
	err := http.ListenAndServe("127.0.0.1:8080", server.Routes())
	if err != nil {
		log.Fatal(err)
	}
}
