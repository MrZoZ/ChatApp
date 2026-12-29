package client

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"chatserver/models"
)

// Run joins the chat on the server and relays the terminal until /quit.
func Run(server, user string) error {
	// Opening the event stream is what joins the chat.
	stream, err := http.Get(server + "/events?user=" + url.QueryEscape(user))
	if err != nil {
		return err
	}
	defer stream.Body.Close() // closing the stream leaves the chat

	if stream.StatusCode != http.StatusOK {
		return responseError(stream)
	}

	done := make(chan error, 2)
	go func() { done <- receive(stream.Body, os.Stdout) }()
	go func() { done <- readInput(os.Stdin, server, user) }()

	return <-done
}

// The timeout is for sending only; the event stream must stay open.
var sender = &http.Client{Timeout: 10 * time.Second}

func send(server string, message models.Message) error {
	body, err := json.Marshal(message)
	if err != nil {
		return err
	}
	response, err := sender.Post(server+"/messages", "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusNoContent {
		return responseError(response)
	}
	return nil
}

func responseError(response *http.Response) error {
	reason, _ := io.ReadAll(io.LimitReader(response.Body, 256))
	return fmt.Errorf("server: %s: %s", response.Status, strings.TrimSpace(string(reason)))
}

// receive prints every "data:" line of the event stream.
func receive(stream io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(stream)
	for scanner.Scan() {
		data, found := strings.CutPrefix(scanner.Text(), "data: ")
		if !found {
			continue
		}
		var message models.Message
		if err := json.Unmarshal([]byte(data), &message); err != nil {
			continue
		}
		show(out, message)
	}
	return errors.New("disconnected from server")
}
