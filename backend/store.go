package main

import (
	"sync"
	"time"
)

type MessageStore struct {
	mu       sync.Mutex
	messages []Message
	nextID   int
}

func (res *MessageStore) Add(roomID int, username string, text string) Message {
	res.mu.Lock()
	defer res.mu.Unlock()
	msg := Message{
		RoomID: roomID,
	}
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

func (res *MessageStore) GetByRoomID(roomID int) []Message {
	res.mu.Lock()
	defer res.mu.Unlock()
	messageList := make([]Message, 0)
	for _, msg := range res.messages {
		if msg.RoomID == roomID {
			messageList = append(messageList, msg)
		}

	}
	return messageList
}
