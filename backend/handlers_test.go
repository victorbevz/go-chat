package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateMessageHandlerSuccess(t *testing.T) {
	messageStore := MessageStore{
		nextID: 1,
	}
	roomStore := RoomStore{
		nextID: 1,
	}
	server := NewServer(&messageStore, &roomStore)
	body := strings.NewReader(`{
    	"username": "Viktor",
    	"text": "Hello"
	}`)
	req := httptest.NewRequest("POST", "/messages", body)
	rec := httptest.NewRecorder()
	server.createMessageHandler(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("Expected: http.StatusCreated, got: %d", rec.Code)
	}
	if len(messageStore.GetAll()) != 1 {
		t.Fatalf("Expected: 1, got: %d", len(messageStore.GetAll()))
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("Expected: application/json, got: %s", rec.Header().Get("Content-Type"))
	}

	var response Message
	decoder := json.NewDecoder(rec.Body)
	err := decoder.Decode(&response)
	if err != nil {
		t.Fatalf("Expected: nil, got: %v", err)
	}
	if response.ID != 1 {
		t.Fatalf("Expected: 1, got: %d", response.ID)
	}
	if response.Username != "Viktor" {
		t.Fatalf("Expected: Viktor, got: %s", response.Username)
	}
	if response.Text != "Hello" {
		t.Fatalf("Expected: Hello, got: %s", response.Text)
	}
	if response.CreatedAt.IsZero() {
		t.Fatalf("Expected: CreatedAt, got: %v", response.CreatedAt)
	}
}

func TestCreateMessageHandlerTrimSpaces(t *testing.T) {
	messageStore := MessageStore{
		nextID: 1,
	}
	roomStore := RoomStore{
		nextID: 1,
	}
	server := NewServer(&messageStore, &roomStore)
	body := strings.NewReader(`{"username": "   Viktor   ", "text": "   Hello world   "}`)
	req := httptest.NewRequest("POST", "/messages", body)
	rec := httptest.NewRecorder()
	server.createMessageHandler(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("Expected: http.StatusCreated, got: %d", rec.Code)
	}
	messages := messageStore.GetAll()
	if len(messages) != 1 {
		t.Fatalf("Expected: 1, got: %d", len(messages))
	}
	if messages[0].Username != "Viktor" {
		t.Fatalf("Expected: Viktor, got: %s", messages[0].Username)
	}
	if messages[0].Text != "Hello world" {
		t.Fatalf("Expected: Hello world, got: %s", messages[0].Text)
	}

	var response Message
	decoder := json.NewDecoder(rec.Body)
	err := decoder.Decode(&response)
	if err != nil {
		t.Fatalf("Expected: nil, got: %v", err)
	}
	if response.Username != "Viktor" {
		t.Fatalf("Expected: Viktor, got: %s", response.Username)
	}
	if response.Text != "Hello world" {
		t.Fatalf("Expected: Hello world, got: %s", response.Text)
	}

}

func TestCreateMessageHandlerErrors(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "invalid_json",
			body:           `{"username": "Viktor", "text":}`,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid JSON",
		}, {
			name:           "empty_username",
			body:           `{"username": "", "text": "Hello"}`,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Username is required",
		}, {
			name:           "empty_text",
			body:           `{"username": "Viktor", "text": ""}`,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Text is required",
		}, {
			name:           "whitespace_username",
			body:           `{"username": "  ", "text": "Hello"}`,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Username is required",
		}, {
			name:           "whitespace_text",
			body:           `{"username": "Viktor", "text":"   "}`,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Text is required",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			messageStore := MessageStore{
				nextID: 1,
			}
			roomStore := RoomStore{
				nextID: 1,
			}
			errs := ErrorResponse{}
			server := NewServer(&messageStore, &roomStore)
			body := strings.NewReader(tt.body)
			req := httptest.NewRequest("POST", "/messages", body)
			rec := httptest.NewRecorder()
			server.createMessageHandler(rec, req)
			if rec.Code != tt.expectedStatus {
				t.Fatalf("Expected: %d, got: %d", tt.expectedStatus, rec.Code)
			}
			decoder := json.NewDecoder(rec.Body)
			err := decoder.Decode(&errs)
			if err != nil {
				t.Fatalf("Expected: nil, got: %v", err)
			}
			if errs.Error != tt.expectedError {
				t.Fatalf("Expected: %s, got: %s", tt.expectedError, errs.Error)
			}
			if messageStore.nextID != 1 {
				t.Fatalf("Expected: 1, got: %d", messageStore.nextID)
			}
			if len(messageStore.GetAll()) != 0 {
				t.Fatalf("Expected: 0, got: %d", len(messageStore.GetAll()))
			}
			if rec.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("Expected: application/json, got: %s", rec.Header().Get("Content-Type"))
			}
		})
	}
}

func TestGetMessagesHandlerEmpty(t *testing.T) {
	messageStore := MessageStore{
		nextID: 1,
	}
	roomStore := RoomStore{
		nextID: 1,
	}
	server := NewServer(&messageStore, &roomStore)
	req := httptest.NewRequest("GET", "/messages", nil)
	rec := httptest.NewRecorder()
	server.getMessagesHandler(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Expected: %d, got: %d", http.StatusOK, rec.Code)
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("Expected: %s, got: %s", "application/json", rec.Header().Get("Content-Type"))
	}
	response := strings.TrimSpace(rec.Body.String())
	if response != "[]" {
		t.Fatalf("Expected: [], got: %s", response)
	}
}

func TestGetMessagesHandlerSuccess(t *testing.T) {
	messageStore := MessageStore{
		nextID: 1,
	}
	roomStore := RoomStore{
		nextID: 1,
	}
	server := NewServer(&messageStore, &roomStore)
	messageStore.Add(0, "Viktor", "Hello")
	messageStore.Add(0, "Alex", "Hi")
	messageStore.Add(0, "John", "How are you?")

	req := httptest.NewRequest("GET", "/messages", nil)
	rec := httptest.NewRecorder()
	server.getMessagesHandler(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Expected: %d, got: %d", http.StatusOK, rec.Code)
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("Expected: %s, got: %s", "application/json", rec.Header().Get("Content-Type"))
	}
	var response []Message
	decoder := json.NewDecoder(rec.Body)
	err := decoder.Decode(&response)
	expected := []Message{
		{ID: 1, Username: "Viktor", Text: "Hello"},
		{ID: 2, Username: "Alex", Text: "Hi"},
		{ID: 3, Username: "John", Text: "How are you?"},
	}
	if err != nil {
		t.Fatalf("Expected: nil, got: %v", err)
	}
	if len(response) != len(expected) {
		t.Fatalf("Expected: %d, got: %d", len(expected), len(response))
	}

	for i, msg := range response {
		if msg.Username != expected[i].Username {
			t.Fatalf("Expected: %s, got: %s", expected[i].Username, msg.Username)
		}
		if msg.Text != expected[i].Text {
			t.Fatalf("Expected: %s, got: %s", expected[i].Text, msg.Text)
		}
		if msg.ID != expected[i].ID {
			t.Fatalf("Expected: %d, got: %d", expected[i].ID, msg.ID)
		}
		if msg.CreatedAt.IsZero() {
			t.Fatalf("Expected: Not Zero, got: %s", msg.CreatedAt)
		}
	}
}

func TestGetMessageByIDHandler(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		expectedStatus int
		expectedID     int
	}{
		{
			name:           "existing_message",
			id:             "2",
			expectedStatus: http.StatusOK,
			expectedID:     2,
		},
		{
			name:           "not_found",
			id:             "999",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "invalid_id",
			id:             "abc",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "negative_id",
			id:             "-1",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			messageStore := MessageStore{
				nextID: 1,
			}
			roomStore := RoomStore{
				nextID: 1,
			}
			server := NewServer(&messageStore, &roomStore)
			messageStore.Add(0, "Viktor", "Hello")
			messageStore.Add(0, "Alex", "Hi")
			mux := server.Routes()
			req := httptest.NewRequest("GET", "/messages/"+tt.id, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != tt.expectedStatus {
				t.Fatalf("Expected: %d, got: %d", tt.expectedStatus, rec.Code)
			}
			if rec.Code == http.StatusOK {
				var response Message
				decoder := json.NewDecoder(rec.Body)
				err := decoder.Decode(&response)
				if err != nil {
					t.Fatalf("Expected: nil, got: %v", err)
				}
				if response.ID != tt.expectedID {
					t.Fatalf("Expected: %d, got: %d", tt.expectedID, response.ID)
				}
			}
		})
	}
}

func TestCreateRoomHandlerSuccess(t *testing.T) {
	messageStore := MessageStore{
		nextID: 1,
	}
	roomStore := RoomStore{
		nextID: 1,
	}
	server := NewServer(&messageStore, &roomStore)
	mux := server.Routes()
	body := strings.NewReader(`{
		"name": "  General  "
	}`)
	req := httptest.NewRequest("POST", "/rooms", body)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("Expected: %d, got: %d", http.StatusCreated, rec.Code)
	}
	if len(roomStore.GetAll()) != 1 {
		t.Fatalf("Expected: %d, got: %d", 1, len(roomStore.GetAll()))
	}
	var response Room
	decoder := json.NewDecoder(rec.Body)
	err := decoder.Decode(&response)
	if err != nil {
		t.Fatalf("Expected: nil, got: %v", err)
	}
	if response.Name != "General" {
		t.Fatalf("Expected: %s, got: %s", "General", response.Name)
	}
	if response.ID != 1 {
		t.Fatalf("Expected: %d, got: %d", 1, response.ID)
	}
	if response.CreatedAt.IsZero() {
		t.Fatalf("Expected time to be set")
	}

}
