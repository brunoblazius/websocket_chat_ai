package services

import (
	"context"

	"ws.com/internal/core/ports"
)

type AIService struct {
	client ports.AIClient
	memory ports.MemoryRepository
}

func NewAIService(client ports.AIClient, memory ports.MemoryRepository) *AIService {
	return &AIService{client: client, memory: memory}
}

func (s *AIService) GenerateStream(ctx context.Context, userID string, prompt string, onToken func(string)) error {
	history, _ := s.memory.GetHistory(ctx, userID)

	s.memory.SaveMessage(ctx, userID, "user", prompt)

	messages := []ports.Message{}

	messages = append(messages, history...)
	messages = append(messages, ports.Message{Role: "user", Content: prompt})

	assistant, err := s.client.StreamCompletionMessages(ctx, messages, onToken)
	if err != nil {
		return err
	}

	s.memory.SaveMessage(ctx, userID, "assistant_ai", assistant)

	return nil
}
