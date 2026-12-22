package server

import (
	"chatserver/models"
	"context"
)

// NewHub creates a hub.
func NewHub() *models.Hub {

	return &models.Hub{
		Clients:    make(map[*models.Client]bool),
		Register:   make(chan *models.Client),
		Unregister: make(chan *models.Client),
		Broadcast:  make(chan string, 64),
	}
}

// Delete a client and closes its channel.
func remove(chatHub *models.Hub, client *models.Client) {

	if chatHub.Clients[client] {
		delete(chatHub.Clients, client)
		close(client.Send)
	}
}

// RunHub handles register, unregister and broadcast until ctx is done.
func RunHub(ctx context.Context, chatHub *models.Hub) {
	for {
		select {
		case client := <-chatHub.Register:
			chatHub.Clients[client] = true

		case client := <-chatHub.Unregister:
			remove(chatHub, client)

		case line := <-chatHub.Broadcast:
			for client := range chatHub.Clients {
				select {
				case client.Send <- line:
				default: // buffer full: client too slow, drop it
					remove(chatHub, client)
				}
			}

		case <-ctx.Done():
			return
		}
	}
}
