package main

import (
	"sync"
	"time"
)

type RoomStore struct {
	mu     sync.Mutex
	rooms  []Room
	nextID int
}

func (res *RoomStore) Add(name string) Room {
	res.mu.Lock()
	defer res.mu.Unlock()
	room := Room{}
	room.ID = res.nextID
	room.Name = name
	room.CreatedAt = time.Now().UTC()
	res.rooms = append(res.rooms, room)
	res.nextID++
	return room
}

func (res *RoomStore) GetAll() []Room {
	roomList := make([]Room, 0)
	res.mu.Lock()
	defer res.mu.Unlock()
	for _, room := range res.rooms {
		roomList = append(roomList, room)
	}
	return roomList
}

func (res *RoomStore) GetByID(id int) (Room, bool) {
	res.mu.Lock()
	defer res.mu.Unlock()
	for _, room := range res.rooms {
		if room.ID == id {
			return room, true
		}
	}
	return Room{}, false
}
