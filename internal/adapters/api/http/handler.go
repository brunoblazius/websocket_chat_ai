package http

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
	"ws.com/internal/core/models"
	"ws.com/internal/core/services"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type ChatHandler struct {
	service *services.ChatService
	Hub     *Hub
}

func NewChatHandler(service *services.ChatService, hub *Hub) *ChatHandler {
	return &ChatHandler{service: service, Hub: hub}
}

func (h *ChatHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	history, err := h.service.GetHistory()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(history)
}

func (h *ChatHandler) HandleConnections(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Erro ao abrir conexão:", err)
		return
	}

	client := &Client{conn: conn, send: make(chan models.Message)}
	h.Hub.register <- client

	go client.WritePump()

	for {
		_, msgBytes, err := client.conn.ReadMessage()
		if err != nil {
			h.Hub.unregister <- client
			break
		}

		var input map[string]string
		err = json.Unmarshal(msgBytes, &input)
		if err != nil {
			continue
		}

		message, err := h.service.SendMessage(input["sender"], input["content"])
		if err == nil {
			h.Hub.broadcast <- message
		}
	}
}
