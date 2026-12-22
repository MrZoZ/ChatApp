package models

import "time"

type Message struct {
	User string
	Text string
	Time time.Time
}
