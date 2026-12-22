package protocol

import (
	"chatserver/models"
	"errors"
	"fmt"
	"strings"
)

const (
	KindJoin = "join"
	KindMsg  = "msg"
	KindExit = "exit"

	separator = "|"
)

var (
	ErrEmptyFrame   = errors.New("protocol: Empty frame")
	ErrUnknownKind  = errors.New("protocol: Unknown frame kind")
	ErrInvalidFrame = errors.New("protocol: Invalid frame")
)

// Strips newlines TO be same Frame format.
func clean(text string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(text)
}

// Encode turns a Frame into one line to send over TCP, ending in "\n".
func Encode(frame models.Frame) string {

	if frame.Kind == KindMsg {
		return fmt.Sprintf("%s|%s|%s\n", frame.Kind, frame.User, clean(frame.Text))
	}
	return fmt.Sprintf("%s|%s\n", frame.Kind, frame.User)
}

// Parse turns one line received from TCP into a Frame.
func Parse(rawLine string) (models.Frame, error) {

	line := strings.TrimRight(rawLine, "\r\n")

	if line == "" {
		return models.Frame{}, ErrEmptyFrame
	}

	kind, _, _ := strings.Cut(line, separator)

	switch kind {

	case KindJoin:

		parts := strings.SplitN(line, separator, 2)
		if len(parts) != 2 || parts[1] == "" {
			return models.Frame{}, ErrInvalidFrame
		}
		return models.Frame{Kind: kind, User: parts[1]}, nil

	case KindExit:

		parts := strings.SplitN(line, separator, 2)
		if len(parts) != 2 || parts[1] == "" {
			return models.Frame{}, ErrInvalidFrame
		}
		return models.Frame{Kind: kind, User: parts[1]}, nil

	case KindMsg:

		parts := strings.SplitN(line, separator, 3)
		if len(parts) != 3 || parts[1] == "" || parts[2] == "" {
			return models.Frame{}, ErrInvalidFrame
		}
		return models.Frame{Kind: kind, User: parts[1], Text: parts[2]}, nil

	default:
		return models.Frame{}, ErrUnknownKind

	}
}
