package models

type Frame struct {
	Kind string // JOIN, MSG or LEAVE
	User string
	Text string // only used by MSG
}
