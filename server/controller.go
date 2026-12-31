package server

import (
	"encoding/json"
	"net/http"
	"strconv"

	"chatserver/models"
	servermodels "chatserver/models/server"
)

const maxBodyBytes = 4096

func Routes(controller *servermodels.Controller) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /messages", func(w http.ResponseWriter, r *http.Request) {
		postMessage(controller, w, r)
	})
	mux.HandleFunc("GET /messages", func(w http.ResponseWriter, r *http.Request) {
		getMessages(controller, w, r)
	})
	return mux
}

func postMessage(controller *servermodels.Controller, w http.ResponseWriter, r *http.Request) {
	var message models.Message
	body := http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := json.NewDecoder(body).Decode(&message); err != nil || message.User == "" || message.Text == "" {
		http.Error(w, "invalid message", http.StatusBadRequest)
		return
	}

	AddMessage(controller.Service, message)
	w.WriteHeader(http.StatusNoContent)
}

func getMessages(controller *servermodels.Controller, w http.ResponseWriter, r *http.Request) {
	after, err := strconv.Atoi(r.URL.Query().Get("after"))
	if err != nil || after < 0 {
		http.Error(w, "invalid after", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(MessagesAfter(controller.Service, after))
}
