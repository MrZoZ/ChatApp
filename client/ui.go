package client

import (
	"bufio"
	"fmt"
	"io"

	"chatserver/models"
)

func readInput(in io.Reader, server, user string) error {
	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		text := scanner.Text()
		if text == "/quit" {
			break
		}
		if text == "" {
			continue
		}
		if err := send(server, models.Message{User: user, Text: text}); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func show(out io.Writer, message models.Message) {
	switch message.Type {
	case models.TypeJoin:
		fmt.Fprintf(out, "* %s joined\n", message.User)
	case models.TypeMsg:
		fmt.Fprintf(out, "%s: %s\n", message.User, message.Text)
	case models.TypeExit:
		fmt.Fprintf(out, "* %s left\n", message.User)
	}
}
