package main

type RoomRepository interface {
	Add(name string) Room
	GetAll() []Room
	GetByID(id int) (Room, bool)
}

type MessageRepository interface {
	Add(roomID int, username string, text string) Message
	GetAll() []Message
	GetByID(id int) (Message, bool)
	GetByRoomID(roomID int) []Message
}
