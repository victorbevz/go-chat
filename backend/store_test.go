package main

import (
	"sync"
	"testing"
)

func TestMessageStoreAdd(t *testing.T) {
	store := MessageStore{
		nextID: 1,
	}
	msg := store.Add("Viktor", "Hello")
	if msg.ID != 1 {
		t.Fatalf("Expected: 1, got: %d", msg.ID)
	}
	if msg.Username != "Viktor" {
		t.Fatalf("Expected: Viktor, got: %s", msg.Username)
	}
	if msg.Text != "Hello" {
		t.Fatalf("Expected: Hello, got: %s", msg.Text)
	}
	if msg.CreatedAt.IsZero() {
		t.Fatalf("Expected: CreatedAt, got: %v", msg.CreatedAt)
	}
	if len(store.messages) != 1 {
		t.Fatalf("Expected: 1, got: %d", len(store.messages))
	}
	if store.nextID != 2 {
		t.Fatalf("Expected: 2, got: %d", store.nextID)
	}

}

func TestMessageStoreGetAll(t *testing.T) {
	store := MessageStore{
		nextID: 1,
	}
	expected := []Message{
		{Username: "Viktor", Text: "Hello"},
		{Username: "Alex", Text: "Hi"},
		{Username: "John", Text: "How are you?"},
	}

	store.Add("Viktor", "Hello")
	store.Add("Alex", "Hi")
	store.Add("John", "How are you?")

	messages := store.GetAll()
	if len(messages) != 3 {
		t.Fatalf("Expected: 3, got: %d", len(messages))
	}
	for i, msg := range messages {
		if msg.ID != i+1 {
			t.Fatalf("Expected: ID %d, got: %d", i+1, msg.ID)
		}
		if msg.Username != expected[i].Username {
			t.Fatalf("Expected: %s, got: %s", expected[i].Username, msg.Username)
		}
		if msg.Text != expected[i].Text {
			t.Fatalf("Expected: %s, got: %s", expected[i].Text, msg.Text)
		}
	}
}

func TestMessageStoreGetAllEmpty(t *testing.T) {
	store := MessageStore{}

	msg := store.GetAll()
	if len(msg) != 0 {
		t.Fatalf("Expected: 0, got: %d", len(msg))
	}
}

func TestMessageStoreGetAllIndependentCopy(t *testing.T) {
	store := MessageStore{
		nextID: 1,
	}
	store.Add("Viktor", "Hello")
	messages := store.GetAll()
	if len(messages) != 1 {
		t.Fatalf("Expected: 1, got: %d", len(messages))
	}
	messages[0].Text = "Changed"
	original := store.GetAll()
	if len(original) != 1 {
		t.Fatalf("Expected: 1, got: %d", len(original))
	}
	if original[0].Text != "Hello" {
		t.Fatalf("Expected: Hello, got: %s", original[0].Text)
	}

}

func TestMessageStoreConcurrentAdd(t *testing.T) {
	store := MessageStore{
		nextID: 1,
	}
	var wg sync.WaitGroup
	wg.Add(100)

	for range 100 {
		go func() {
			defer wg.Done()
			store.Add("Viktor", "Hello")
		}()
	}
	wg.Wait()
	messages := store.GetAll()
	if len(messages) != 100 {
		t.Fatalf("Expected: 100, got: %d", len(messages))
	}
	seen := make(map[int]bool)
	for _, msg := range messages {
		if seen[msg.ID] {
			t.Fatalf("Duplicate ID: %d", msg.ID)
		}

		seen[msg.ID] = true

		if msg.ID < 1 || msg.ID > 100 {
			t.Fatalf("Invalid ID: %d ", msg.ID)
		}
	}
	if store.nextID != 101 {
		t.Fatalf("Expected: 101, got: %d", store.nextID)
	}
}
