package http

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
	"ws.com/internal/core/services"
)

type AIHandler struct {
	service *services.AIService
}

func NewAIHandler(service *services.AIService) *AIHandler {
	return &AIHandler{service: service}
}

var upgraderAi = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func (h *AIHandler) HandleAIStream(w http.ResponseWriter, r *http.Request) {
	conn, err := upgraderAi.Upgrade(w, r, nil)
	if err != nil {
		log.Println("erro ao abrir conexão websocket:", err)
		return
	}
	defer conn.Close()

	for {
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			log.Println("erro ao ler mensagem:", err)
			break
		}

		var req map[string]string
		err = json.Unmarshal(msgBytes, &req)
		if err != nil {
			continue
		}

		prompt := req["content"]
		ctx := context.Background()
		err = h.service.GenerateStream(ctx, "123", prompt, func(token string) {
			conn.WriteMessage(websocket.TextMessage, []byte(token))
		})
		if err != nil {
			conn.WriteMessage(websocket.TextMessage, []byte("Erro: "+err.Error()))
		}
	}
}
