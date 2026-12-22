package server

import "time"

type Message struct {
	User string
	Text string
	Time time.Time
}
