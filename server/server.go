package server

import (
	"log"
	"net/http"

	servermodels "chatserver/models/server"
)

func Run(addr string) error {
	controller := &servermodels.Controller{Service: &servermodels.Service{}}

	log.Printf("chat server listening on %s", addr)
	return http.ListenAndServe(addr, Routes(controller))
}
