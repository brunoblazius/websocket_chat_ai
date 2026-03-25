package app

import (
	"os"

	openai2 "ws.com/internal/adapters/ai/openai"
	"ws.com/internal/adapters/api/http"
	"ws.com/internal/adapters/repository/memory"
	"ws.com/internal/core/services"
	"ws.com/internal/infrastructure/db"
)

type App struct {
	ChatHandler *http.ChatHandler
	AIHandler   *http.AIHandler
	Redis       *db.RedisClient
}

func NewApp() *App {
	redisHost := os.Getenv("REDIS_HOST")
	if redisHost == "" {
		redisHost = "localhost"
	}
	redisPort := os.Getenv("REDIS_PORT")
	if redisPort == "" {
		redisPort = "6379"
	}

	redisClient := db.NewRedisClient(
		redisHost,
		redisPort,
		"",
		0,
	)

	repos := memory.NewMemoryChatRepository()
	service := services.NewChatService(repos)
	hub := http.NewHub()
	handler := http.NewChatHandler(service, hub)

	// -------------------------
	// 🚀 Módulo de IA
	// -------------------------
	apiKey := os.Getenv("OPENAI_API_KEY")
	openai := openai2.NewOpenAIAdapter(apiKey)

	// memory repo AGORA PERSISTENTE
	repo := memory.NewRedisMemoryRepository(redisClient)
	aiService := services.NewAIService(openai, repo)
	aiHandler := http.NewAIHandler(aiService)

	return &App{handler, aiHandler, redisClient}
}
