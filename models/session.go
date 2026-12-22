package models

import "net"

type Session struct {
	Conn       net.Conn
	Client     *Client
	Controller *ChatController
}
