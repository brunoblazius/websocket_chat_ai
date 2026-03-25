package services

import (
	"time"

	"ws.com/internal/core/models"
	"ws.com/internal/infrastructure/db/interface"
)

type ChatService struct {
	repo _interface.ChatRepository
}

func NewChatService(repo _interface.ChatRepository) *ChatService {
	return &ChatService{repo: repo}
}

func (service *ChatService) SendMessage(sender, content string) (models.Message, error) {
	msg := models.Message{
		Sender:    sender,
		Content:   content,
		Timestamp: time.Now(),
	}

	if err := service.repo.SaveMessage(msg); err != nil {
		return models.Message{}, err
	}

	return msg, nil
}

func (service *ChatService) GetHistory() ([]models.Message, error) {
	return service.repo.GetHistory()
}
