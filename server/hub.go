package server

import (
	"context"

	"chatserver/models"
	servermodels "chatserver/models/server"
)

// NewHub creates a hub.
func NewHub() *servermodels.Hub {
	return &servermodels.Hub{
		Clients:    make(map[string]*servermodels.Client),
		Register:   make(chan servermodels.Registration),
		Unregister: make(chan *servermodels.Client),
		Broadcast:  make(chan models.Message, 64),
		Publish:    make(chan servermodels.Publication),
	}
}

// Delete a client and closes its channel.
func remove(chatHub *servermodels.Hub, client *servermodels.Client) {
	// Compare the pointer: the name may already belong to a newer client.
	if chatHub.Clients[client.User] == client {
		delete(chatHub.Clients, client.User)
		close(client.Send)
	}
}

// Sends a message to every client.
func deliver(chatHub *servermodels.Hub, message models.Message) {
	for _, client := range chatHub.Clients {
		select {
		case client.Send <- message:
		default: // buffer full: client too slow, drop it
			remove(chatHub, client)
		}
	}
}

// RunHub owns the client map until ctx is done.
func RunHub(ctx context.Context, chatHub *servermodels.Hub) {
	for {
		select {
		case registration := <-chatHub.Register:
			_, taken := chatHub.Clients[registration.Client.User]
			if !taken {
				chatHub.Clients[registration.Client.User] = registration.Client
			}
			registration.Result <- !taken

		case client := <-chatHub.Unregister:
			remove(chatHub, client)

		case message := <-chatHub.Broadcast:
			deliver(chatHub, message)

		case publication := <-chatHub.Publish:
			_, joined := chatHub.Clients[publication.Message.User]
			if joined {
				deliver(chatHub, publication.Message)
			}
			publication.Result <- joined

		case <-ctx.Done():
			return
		}
	}
}
