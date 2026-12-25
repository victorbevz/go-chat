package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

func (res *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))

}

func (res *Server) createMessageHandler(w http.ResponseWriter, r *http.Request) {
	req := CreateMessageRequest{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	username := strings.TrimSpace(req.Username)
	text := strings.TrimSpace(req.Text)
	if username == "" {
		writeError(w, http.StatusBadRequest, "Username is required")
		return
	}
	if text == "" {
		writeError(w, http.StatusBadRequest, "Text is required")
		return
	}
	msg := res.messageStore.Add(0, username, text)
	writeJSON(w, http.StatusCreated, msg)

}

func (res *Server) getMessagesHandler(w http.ResponseWriter, r *http.Request) {
	messages := res.messageStore.GetAll()
	writeJSON(w, http.StatusOK, messages)
}

func (res *Server) getMessageByIDHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	msg, ok := res.messageStore.GetByID(id)
	if !ok {
		writeError(w, http.StatusNotFound, "Message not found")
		return
	}
	writeJSON(w, http.StatusOK, msg)

}

func (res *Server) createRoomHandler(w http.ResponseWriter, r *http.Request) {
	req := CreateRoomRequest{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "Name is required")
		return
	}
	room := res.roomStore.Add(name)
	writeJSON(w, http.StatusCreated, room)
}

func (res *Server) getRoomsHandler(w http.ResponseWriter, r *http.Request) {
	rooms := res.roomStore.GetAll()
	writeJSON(w, http.StatusOK, rooms)
}

func (res *Server) getRoomByIDHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	room, ok := res.roomStore.GetByID(id)
	if !ok {
		writeError(w, http.StatusNotFound, "Room not found")
		return
	}
	writeJSON(w, http.StatusOK, room)
}

func (res *Server) createRoomMessageHandler(w http.ResponseWriter, r *http.Request) {
	roomIDStr := r.PathValue("id")
	roomID, err := strconv.Atoi(roomIDStr)
	if err != nil || roomID < 1 {
		writeError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	_, ok := res.roomStore.GetByID(roomID)
	if !ok {
		writeError(w, http.StatusNotFound, "Room not found")
		return
	}
	req := CreateMessageRequest{}
	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	username := strings.TrimSpace(req.Username)
	text := strings.TrimSpace(req.Text)
	if username == "" {
		writeError(w, http.StatusBadRequest, "Username is required")
		return
	}
	if text == "" {
		writeError(w, http.StatusBadRequest, "Text is required")
		return
	}
	msg := res.messageStore.Add(roomID, username, text)
	writeJSON(w, http.StatusCreated, msg)
}

func (res *Server) getRoomMessagesHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	_, ok := res.roomStore.GetByID(id)
	if !ok {
		writeError(w, http.StatusNotFound, "Room not found")
		return
	}
	msgs := res.messageStore.GetByRoomID(id)
	writeJSON(w, http.StatusOK, msgs)
}
