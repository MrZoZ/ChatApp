package models

type Client struct {
	User string
	Send chan string // Ready to write to this client's connection
}
