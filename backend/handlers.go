package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

func (res *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))

}

func (res *Server) createMessageHandler(w http.ResponseWriter, r *http.Request) {
	request, err := decodeMessageRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	msg := res.messageStore.Add(0, request.Username, request.Text)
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
	request, err := decodeMessageRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	msg := res.messageStore.Add(roomID, request.Username, request.Text)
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

func decodeMessageRequest(r *http.Request) (CreateMessageRequest, error) {
	req := CreateMessageRequest{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&req)
	if err != nil {
		err = errors.New("Invalid JSON")
		return CreateMessageRequest{}, err
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Text = strings.TrimSpace(req.Text)
	if req.Username == "" {
		err = errors.New("Username is required")
		return CreateMessageRequest{}, err
	}
	if req.Text == "" {
		err = errors.New("Text is required")
		return CreateMessageRequest{}, err
	}
	return req, nil
}
