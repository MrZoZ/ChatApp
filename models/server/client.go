package server

import "chatserver/models"

type Client struct {
	User string
	Send chan models.Message // Ready to write to this client's event stream
}
