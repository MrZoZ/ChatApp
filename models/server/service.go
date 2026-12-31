package server

import (
	"sync"

	"chatserver/models"
)

type Service struct {
	Lock     sync.Mutex
	Messages []models.Message
}
