package server

import (
	"chatserver/models"
	servermodels "chatserver/models/server"
	"chatserver/protocol"
	"time"
)

// Creates the service around one shared hub.
func NewService(chatHub *servermodels.Hub) *servermodels.Service {
	return &servermodels.Service{Hub: chatHub}
}

// Broadcasts join or exit notice.
func announce(service *servermodels.Service, kind, user string) {
	service.Hub.Broadcast <- protocol.Encode(models.Frame{Kind: kind, User: user})
}

// Add the client to the hub and yse7 eh 7d dakhal.
func Join(service *servermodels.Service, client *servermodels.Client) {
	service.Hub.Register <- client
	announce(service, protocol.KindJoin, client.User)
}

// Removes the client from the hub and tells everyone else.
func Leave(service *servermodels.Service, client *servermodels.Client) {
	service.Hub.Unregister <- client
	announce(service, protocol.KindExit, client.User)
}

// Broadcasts a chat message to everyone.
func SendMessage(service *servermodels.Service, user, text string) {
	message := servermodels.Message{User: user, Text: text, Time: time.Now()}

	line := protocol.Encode(models.Frame{
		Kind: protocol.KindMsg,
		User: message.User,
		Text: message.Text,
	})
	service.Hub.Broadcast <- line
}
