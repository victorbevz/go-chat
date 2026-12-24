package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMessagesIntegration(t *testing.T) {
	messageStore := MessageStore{
		nextID: 1,
	}
	roomStore := RoomStore{
		nextID: 1,
	}
	server := NewServer(&messageStore, &roomStore)
	mux := server.Routes()
	body1 := strings.NewReader(`{"username": "Viktor", "text": "Hello"}`)
	body2 := strings.NewReader(`{"username": "Alex", "text": "Hi"}`)
	req1 := httptest.NewRequest("POST", "/messages", body1)
	rec1 := httptest.NewRecorder()
	req2 := httptest.NewRequest("POST", "/messages", body2)
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusCreated {
		t.Fatalf("Expected: %d, got: %d", http.StatusCreated, rec1.Code)
	}
	mux.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusCreated {
		t.Fatalf("Expected: %d, got: %d", http.StatusCreated, rec2.Code)
	}
	req := httptest.NewRequest("GET", "/messages", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Expected: %d, got: %d", http.StatusOK, rec.Code)
	}
	if http.Header(rec.Header()).Get("Content-Type") != "application/json" {
		t.Fatalf("Expected: %s, got: %s", "application/json", rec.Header().Get("Content-Type"))
	}
	var response []Message
	decoder := json.NewDecoder(rec.Body)
	err := decoder.Decode(&response)
	expected := []Message{
		{ID: 1, Username: "Viktor", Text: "Hello"},
		{ID: 2, Username: "Alex", Text: "Hi"},
	}
	if err != nil {
		t.Fatalf("Expected: nil, got: %v", err)
	}
	if len(response) != len(expected) {
		t.Fatalf("Expected: %d, got: %d", len(expected), len(response))
	}
	for i, msg := range response {
		if msg.CreatedAt.IsZero() {
			t.Fatalf("Expected: Not Zero, got: %s", msg.CreatedAt)
		}
		if msg.Username != expected[i].Username {
			t.Fatalf("Expected: %s, got: %s", expected[i].Username, msg.Username)
		}
		if msg.Text != expected[i].Text {
			t.Fatalf("Expected: %s, got: %s", expected[i].Text, msg.Text)
		}
		if msg.ID != expected[i].ID {
			t.Fatalf("Expected: %d, got: %d", expected[i].ID, msg.ID)
		}
	}
}
