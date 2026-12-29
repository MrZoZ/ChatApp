package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"chatserver/models"
	servermodels "chatserver/models/server"
)

const (
	maxUserLength = 32
	maxBodyBytes  = 4096

	writeTimeout = 10 * time.Second
	pingInterval = 30 * time.Second
)

// NewController creates the controller around the service.
func NewController(service *servermodels.Service) *servermodels.Controller {
	return &servermodels.Controller{Service: service}
}

// Routes maps each HTTP endpoint to its handler.
func Routes(controller *servermodels.Controller) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /events", func(w http.ResponseWriter, r *http.Request) {
		handleEvents(controller, w, r)
	})
	mux.HandleFunc("POST /messages", func(w http.ResponseWriter, r *http.Request) {
		handleMessage(controller, w, r)
	})
	return mux
}

func validUser(user string) bool {
	return strings.TrimSpace(user) != "" &&
		utf8.RuneCountInString(user) <= maxUserLength &&
		strings.IndexFunc(user, unicode.IsControl) < 0
}

// handleEvents joins the user and streams messages (Server-Sent Events).
// The user leaves when the request ends.
func handleEvents(controller *servermodels.Controller, w http.ResponseWriter, r *http.Request) {
	user := r.URL.Query().Get("user")
	if !validUser(user) {
		http.Error(w, "invalid username", http.StatusBadRequest)
		return
	}

	client, err := Join(controller.Service, user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	defer Leave(controller.Service, client)

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")

	stream := http.NewResponseController(w)

	// write sends one chunk and reports whether the client is still there.
	write := func(chunk string) bool {
		if err := stream.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
			return false
		}
		if _, err := fmt.Fprint(w, chunk); err != nil {
			return false
		}
		return stream.Flush() == nil
	}

	// Send the headers now, so the client knows it has joined.
	if !write(": joined\n\n") {
		return
	}

	ping := time.NewTicker(pingInterval)
	defer ping.Stop()

	for {
		select {
		case message, ok := <-client.Send:
			if !ok { // hub closed the channel: client too slow
				return
			}
			data, err := json.Marshal(message)
			if err != nil || !write("data: "+string(data)+"\n\n") {
				return
			}
		case <-ping.C:
			if !write(": ping\n\n") {
				return
			}
		case <-r.Context().Done(): // client disconnected or server stopping
			return
		}
	}
}

// handleMessage accepts one chat message as JSON.
func handleMessage(controller *servermodels.Controller, w http.ResponseWriter, r *http.Request) {
	var message models.Message

	body := http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := json.NewDecoder(body).Decode(&message); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "message too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if message.User == "" || message.Text == "" {
		http.Error(w, "user and text are required", http.StatusBadRequest)
		return
	}

	if err := SendMessage(controller.Service, message.User, message.Text); err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
