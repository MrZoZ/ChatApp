package server

import (
	"errors"
	"time"

	"chatserver/models"
	servermodels "chatserver/models/server"
)

var (
	ErrNameTaken = errors.New("username is already taken")
	ErrNotJoined = errors.New("join first")
)

// Creates the service around one shared hub.
func NewService(chatHub *servermodels.Hub) *servermodels.Service {
	return &servermodels.Service{Hub: chatHub}
}

// Broadcasts join or exit notice.
func announce(service *servermodels.Service, kind, user string) {
	service.Hub.Broadcast <- models.Message{Type: kind, User: user, Time: time.Now()}
}

// Add the client to the hub and yse7 7d dakhal.
func Join(service *servermodels.Service, user string) (*servermodels.Client, error) {
	client := &servermodels.Client{User: user, Send: make(chan models.Message, 16)}
	result := make(chan bool, 1)

	service.Hub.Register <- servermodels.Registration{Client: client, Result: result}
	if !<-result {
		return nil, ErrNameTaken
	}

	announce(service, models.TypeJoin, user)
	return client, nil
}

// Removes the client from the hub and tells everyone else.
func Leave(service *servermodels.Service, client *servermodels.Client) {
	service.Hub.Unregister <- client
	announce(service, models.TypeExit, client.User)
}

// Broadcasts a chat message to everyone.
func SendMessage(service *servermodels.Service, user, text string) error {
	result := make(chan bool, 1)

	service.Hub.Publish <- servermodels.Publication{
		Message: models.Message{Type: models.TypeMsg, User: user, Text: text, Time: time.Now()},
		Result:  result,
	}
	if !<-result {
		return ErrNotJoined
	}
	return nil
}
