package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"chatserver/models"
)

var httpClient = &http.Client{Timeout: 10 * time.Second}

func Run(server, user string) error {
	done := make(chan error, 2)
	go func() { done <- receive(server, os.Stdout) }()
	go func() { done <- readInput(os.Stdin, server, user) }()

	return <-done
}

func send(server string, message models.Message) error {
	body, err := json.Marshal(message)
	if err != nil {
		return err
	}
	response, err := httpClient.Post(server+"/messages", "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusNoContent {
		return fmt.Errorf("send failed: %s", response.Status)
	}
	return nil
}

func fetch(server string, after int) ([]models.Message, error) {
	response, err := httpClient.Get(fmt.Sprintf("%s/messages?after=%d", server, after))
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch failed: %s", response.Status)
	}

	var messages []models.Message
	err = json.NewDecoder(response.Body).Decode(&messages)
	return messages, err
}
