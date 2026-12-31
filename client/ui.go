package client

import (
	"bufio"
	"fmt"
	"io"
	"time"

	"chatserver/models"
)

const pollInterval = time.Second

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

func receive(server string, out io.Writer) error {
	seen := 0
	for {
		messages, err := fetch(server, seen)
		if err != nil {
			return err
		}
		for _, message := range messages {
			fmt.Fprintf(out, "%s: %s\n", message.User, message.Text)
		}
		seen += len(messages)
		time.Sleep(pollInterval)
	}
}
