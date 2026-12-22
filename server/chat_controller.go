package server

import (
	"errors"

	"chatserver/models"
	"chatserver/protocol"
)

var (
	ErrNotJoined     = errors.New("controller: send join first")
	ErrAlreadyJoined = errors.New("controller: already joined")
)

// NewChatController creates the controller around the service.
func NewChatController(service *models.ChatService) *models.ChatController {
	return &models.ChatController{Service: service}
}

// Handle routes one parsed frame from a client to the service.
func Handle(controller *models.ChatController, client *models.Client, frame models.Frame) error {
	switch frame.Kind {

	case protocol.KindJoin:
		if client.User != "" {
			return ErrAlreadyJoined
		}
		client.User = frame.User
		Join(controller.Service, client)

	case protocol.KindMsg:
		if client.User == "" {
			return ErrNotJoined
		}
		SendMessage(controller.Service, client.User, frame.Text)

	case protocol.KindExit:
		Disconnect(controller, client)

	default:
		return protocol.ErrUnknownKind
	}
	return nil
}

// Disconnect removes the client once; calling it again does nothing.
func Disconnect(controller *models.ChatController, client *models.Client) {
	if client.User == "" {
		return
	}
	Leave(controller.Service, client)
	client.User = ""
}
