package main

import (
	"log"
	"net/http"

	"ws.com/internal/app"
)

func main() {
	appInstance := app.NewApp()
	go appInstance.ChatHandler.Hub.Run()

	http.HandleFunc("/ws", appInstance.ChatHandler.HandleConnections)
	http.HandleFunc("/history", appInstance.ChatHandler.GetHistory)

	// 🚀 Novo WebSocket de IA
	http.HandleFunc("/ws/ai", appInstance.AIHandler.HandleAIStream)

	log.Println("Servidor WebSocket rodando em :3000/ws e IA em :3000/ws/ai")
	if err := http.ListenAndServe(":3000", nil); err != nil {
		log.Fatal("Erro ao iniciar servidor:", err)
	}
}
