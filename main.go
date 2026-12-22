package main

import (
	"log"
	"net/http"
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

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)

	err := http.ListenAndServe("127.0.0.1:8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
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
