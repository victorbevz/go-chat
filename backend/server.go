package main

import "net/http"

type Server struct {
	store *MessageStore
}

func (res *Server) Routes() http.Handler {

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", res.healthHandler)
	mux.HandleFunc("POST /messages", res.createMessageHandler)
	mux.HandleFunc("GET /messages", res.getMessagesHandler)
	mux.HandleFunc("GET /messages/{id}", res.getMessageByIDHandler)
	return mux
}

func NewServer(store *MessageStore) *Server {
	return &Server{store: store}
}
