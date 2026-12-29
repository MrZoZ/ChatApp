package server

import "chatserver/models"

type Hub struct {
	Clients    map[string]*Client // joined clients by username
	Register   chan Registration
	Unregister chan *Client
	Broadcast  chan models.Message // join and exit notices
	Publish    chan Publication    // chat messages
}

// Registration asks the hub to add a client; false means the name is taken.
type Registration struct {
	Client *Client
	Result chan bool
}

// Publication asks the hub to send a chat message; false means the sender has not joined.
type Publication struct {
	Message models.Message
	Result  chan bool
}
