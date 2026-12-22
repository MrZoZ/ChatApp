package server

import (
	"context"
	"log"

	"chatserver/models"
	"chatserver/server/controllers"
	"chatserver/server/hub"
	"chatserver/server/services"
	"chatserver/server/tcp"
)

// Run wires everything together and serves until ctx is done.
func Run(ctx context.Context, addr string) error {
	chatHub := hub.New()

	hubCtx, stopHub := context.WithCancel(context.Background())
	hubDone := make(chan struct{})
	go func() {
		hub.Run(hubCtx, chatHub)
		close(hubDone)
	}()

	service := services.NewChatService(chatHub)
	controller := controllers.NewChatController(service)

	log.Printf("chat server listening on %s", addr)
	err := tcp.Listen(ctx, &models.Listener{Addr: addr, Controller: controller})

	// Sessions are finished by now, so it is safe to stop the hub.
	stopHub()
	<-hubDone
	log.Println("server stopped")
	return err
}
