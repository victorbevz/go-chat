package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type RoomStub struct {
}

func (res *RoomStub) Add(name string) Room {
	return Room{}
}

func (res *RoomStub) GetAll() []Room {
	return []Room{}
}

func (res *RoomStub) GetByID(id int) (Room, bool) {
	return Room{ID: 42, Name: "Test Room"}, true
}

func TestGetRoomByIDWithStub(t *testing.T) {
	messageStore := MessageStore{
		nextID: 1,
	}
	roomStub := RoomStub{}
	server := NewServer(&messageStore, &roomStub)
	mux := server.Routes()
	req := httptest.NewRequest("GET", "/rooms/999", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Expected: %d, got: %d", http.StatusOK, rec.Code)
	}
	var response Room
	decoder := json.NewDecoder(rec.Body)
	err := decoder.Decode(&response)
	if err != nil {
		t.Fatalf("Expected: nil, got: %v", err)
	}
	if response.Name != "Test Room" {
		t.Fatalf("Expected: %s, got: %s", "Test Room", response.Name)
	}
	if response.ID != 42 {
		t.Fatalf("Expected: %d, got: %d", 42, response.ID)
	}
}
