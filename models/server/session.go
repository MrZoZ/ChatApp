package server

import "net"

type Session struct {
	Conn       net.Conn
	Client     *Client
	Controller *Controller
}
