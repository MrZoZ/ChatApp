package server

import (
	servermodels "chatserver/models/server"
	"context"
)

// NewHub creates a hub.
func NewHub() *servermodels.Hub {

	return &servermodels.Hub{
		Clients:    make(map[*servermodels.Client]bool),
		Register:   make(chan *servermodels.Client),
		Unregister: make(chan *servermodels.Client),
		Broadcast:  make(chan string, 64),
	}
}

// Delete a client and closes its channel.
func remove(chatHub *servermodels.Hub, client *servermodels.Client) {

	if chatHub.Clients[client] {
		delete(chatHub.Clients, client)
		close(client.Send)
	}
}

// RunHub handles register, unregister and broadcast until ctx is done.
func RunHub(ctx context.Context, chatHub *servermodels.Hub) {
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
