package server

import (
	"context"
	"log"

	servermodels "chatserver/models/server"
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

	service := NewService(chatHub)
	controller := NewController(service)

	log.Printf("chat server listening on %s", addr)
	err := Listen(ctx, &servermodels.Listener{Addr: addr, Controller: controller})

	// Sessions are finished by now, so it is safe to stop the hub.
	stopHub()
	<-hubDone
	log.Println("server stopped")
	return err
}
