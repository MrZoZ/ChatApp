package server

import (
	"context"
	"log"

	"chatserver/models"
)

// Run wires everything together and serves until ctx is done.
func Run(ctx context.Context, addr string) error {
	chatHub := NewHub()

	hubCtx, stopHub := context.WithCancel(context.Background())
	hubDone := make(chan struct{})
	go func() {
		RunHub(hubCtx, chatHub)
		close(hubDone)
	}()

	service := NewChatService(chatHub)
	controller := NewChatController(service)

	log.Printf("chat server listening on %s", addr)
	err := Listen(ctx, &models.Listener{Addr: addr, Controller: controller})

	// Sessions are finished by now, so it is safe to stop the hub.
	stopHub()
	<-hubDone
	log.Println("server stopped")
	return err
}
