package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type RoomSpy struct {
	calls  int
	lastID int
}

func (res *RoomSpy) Add(name string) Room {
	return Room{}
}

func (res *RoomSpy) GetAll() []Room {
	return []Room{}
}

func (res *RoomSpy) GetByID(id int) (Room, bool) {
	res.calls++
	res.lastID = id
	return Room{ID: id, Name: "Test Room"}, true
}

func TestGetRoomByIDWithSpy(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		expectedStatus int
		expectedCalls  int
		expectedID     int
	}{
		{
			name:           "valid_id",
			id:             "25",
			expectedStatus: http.StatusOK,
			expectedCalls:  1,
			expectedID:     25,
		},
		{
			name:           "invalid_id",
			id:             "abc",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "zero_id",
			id:             "0",
			expectedStatus: http.StatusBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			messageStore := MessageStore{
				nextID: 1,
			}
			roomSpy := RoomSpy{}
			server := NewServer(&messageStore, &roomSpy)
			mux := server.Routes()
			req := httptest.NewRequest("GET", "/rooms/"+tt.id, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != tt.expectedStatus {
				t.Fatalf("Expected: %d, got: %d", tt.expectedStatus, rec.Code)
			}
			if roomSpy.calls != tt.expectedCalls {
				t.Fatalf("Expected: %d, got: %d", tt.expectedCalls, roomSpy.calls)
			}
			if roomSpy.lastID != tt.expectedID {
				t.Fatalf("Expected: %d, got: %d", tt.expectedID, roomSpy.lastID)
			}
		})
	}
}
