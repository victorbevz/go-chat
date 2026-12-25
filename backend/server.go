package main

import "net/http"

type Server struct {
	messageStore *MessageStore
	roomStore    *RoomStore
}

func (res *Server) Routes() http.Handler {

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", res.healthHandler)
	mux.HandleFunc("POST /messages", res.createMessageHandler)
	mux.HandleFunc("GET /messages", res.getMessagesHandler)
	mux.HandleFunc("GET /messages/{id}", res.getMessageByIDHandler)
	mux.HandleFunc("POST /rooms", res.createRoomHandler)
	mux.HandleFunc("GET /rooms", res.getRoomsHandler)
	mux.HandleFunc("GET /rooms/{id}", res.getRoomByIDHandler)
	mux.HandleFunc("POST /rooms/{id}/messages", res.createRoomMessageHandler)
	mux.HandleFunc("GET /rooms/{id}/messages", res.getRoomMessagesHandler)
	return mux
}

func NewServer(messageStore *MessageStore, roomStore *RoomStore) *Server {
	return &Server{messageStore: messageStore, roomStore: roomStore}
}
