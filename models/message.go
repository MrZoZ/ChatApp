package models

import "time"

// Kinds of message sent to clients.
const (
	TypeJoin = "join"
	TypeMsg  = "msg"
	TypeExit = "exit"
)

// where the client only fills in User and Text.
type Message struct {
	Type string    `json:"type"`
	User string    `json:"user"`
	Text string    `json:"text,omitempty"` // only used by msg
	Time time.Time `json:"time"`
}
