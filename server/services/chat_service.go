package services

import (
	"chatserver/models"
	"chatserver/protocol"
	"time"
)

// Creates the service around one shared hub.
func NewChatService(chatHub *models.Hub) *models.ChatService {
	return &models.ChatService{Hub: chatHub}
}

// Broadcasts join or exit notice.
func announce(service *models.ChatService, kind, user string) {
	service.Hub.Broadcast <- protocol.Encode(models.Frame{Kind: kind, User: user})
}

// Add the client to the hub and yse7 eh 7d dakhal.
func Join(service *models.ChatService, client *models.Client) {
	service.Hub.Register <- client
	announce(service, protocol.KindJoin, client.User)
}

// Removes the client from the hub and tells everyone else.
func Leave(service *models.ChatService, client *models.Client) {
	service.Hub.Unregister <- client
	announce(service, protocol.KindExit, client.User)
}

// Broadcasts a chat message to everyone.
func SendMessage(service *models.ChatService, user, text string) {
	message := models.Message{User: user, Text: text, Time: time.Now()}

	line := protocol.Encode(models.Frame{
		Kind: protocol.KindMsg,
		User: message.User,
		Text: message.Text,
	})
	service.Hub.Broadcast <- line
}
