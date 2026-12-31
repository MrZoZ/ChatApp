package server

import (
	"slices"

	"chatserver/models"
	servermodels "chatserver/models/server"
)

func AddMessage(service *servermodels.Service, message models.Message) {
	service.Lock.Lock()
	defer service.Lock.Unlock()

	service.Messages = append(service.Messages, message)
}

func MessagesAfter(service *servermodels.Service, after int) []models.Message {
	service.Lock.Lock()
	defer service.Lock.Unlock()

	after = min(after, len(service.Messages))
	return slices.Clone(service.Messages[after:])
}
