package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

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
	room, status, err := res.getRoomFromRequest(r)
	if err != nil {
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, room)
}

func (res *Server) createRoomMessageHandler(w http.ResponseWriter, r *http.Request) {
	room, status, err := res.getRoomFromRequest(r)
	if err != nil {
		writeError(w, status, err.Error())
		return
	}
	request, err := decodeMessageRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	msg := res.messageStore.Add(room.ID, request.Username, request.Text)
	writeJSON(w, http.StatusCreated, msg)
}

func (res *Server) getRoomMessagesHandler(w http.ResponseWriter, r *http.Request) {
	room, status, err := res.getRoomFromRequest(r)
	if err != nil {
		writeError(w, status, err.Error())
		return
	}
	msgs := res.messageStore.GetByRoomID(room.ID)
	writeJSON(w, http.StatusOK, msgs)
}

func (res *Server) getRoomFromRequest(r *http.Request) (room Room, status int, err error) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id < 1 {
		return Room{}, http.StatusBadRequest, errors.New("Invalid ID")
	}
	room, ok := res.roomStore.GetByID(id)
	if !ok {
		return Room{}, http.StatusNotFound, errors.New("Room not found")
	}
	return room, http.StatusOK, nil

}
