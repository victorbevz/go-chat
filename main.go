package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Message struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

type MessageStore struct {
	mu       sync.Mutex
	messages []Message
	nextID   int
}

type CreateMessageRequest struct {
	Username string `json:"username"`
	Text     string `json:"text"`
}

type Server struct {
	store *MessageStore
}

func main() {
	store := &MessageStore{
		nextID: 1,
	}
	server := &Server{
		store: store,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", server.healthHandler)
	mux.HandleFunc("POST /messages", server.createMessageHandler)
	mux.HandleFunc("GET /messages", server.getMessagesHandler)
	mux.HandleFunc("GET /messages/{id}", server.getMessageByIDHandler)

	err := http.ListenAndServe("127.0.0.1:8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}

func (res *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))

}

func (res *MessageStore) Add(username string, text string) Message {
	res.mu.Lock()
	defer res.mu.Unlock()
	msg := Message{}
	msg.ID = res.nextID
	msg.Username = username
	msg.Text = text
	msg.CreatedAt = time.Now().UTC()
	res.messages = append(res.messages, msg)
	res.nextID++
	return msg
}

func (res *MessageStore) GetAll() []Message {
	messageList := make([]Message, 0)
	res.mu.Lock()
	defer res.mu.Unlock()
	for _, msg := range res.messages {
		messageList = append(messageList, msg)
	}
	return messageList
}

func (res *Server) createMessageHandler(w http.ResponseWriter, r *http.Request) {
	req := CreateMessageRequest{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	username := strings.TrimSpace(req.Username)
	text := strings.TrimSpace(req.Text)
	if username == "" {
		http.Error(w, "Username is required", http.StatusBadRequest)
		return
	}
	if text == "" {
		http.Error(w, "Text is required", http.StatusBadRequest)
		return
	}
	msg := res.store.Add(username, text)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(msg)
	if err != nil {
		log.Println(err)
	}

}

func (res *Server) getMessagesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	err := json.NewEncoder(w).Encode(res.store.GetAll())
	if err != nil {
		log.Println(err)
	}
}

func (res *MessageStore) GetByID(id int) (Message, bool) {
	res.mu.Lock()
	defer res.mu.Unlock()
	for _, msg := range res.messages {

		if msg.ID == id {
			return msg, true
		}

	}
	return Message{}, false
}

func (res *Server) getMessageByIDHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id < 1 {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	msg, ok := res.store.GetByID(id)
	if !ok {
		http.Error(w, "Message not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(msg)
	if err != nil {
		log.Println(err)
	}

}
