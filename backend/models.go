package main

import "time"

type Message struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}
type CreateMessageRequest struct {
	Username string `json:"username"`
	Text     string `json:"text"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
