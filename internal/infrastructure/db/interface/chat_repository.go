package _interface

import "ws.com/internal/core/models"

type ChatRepository interface {
	SaveMessage(msg models.Message) error
	GetHistory() ([]models.Message, error)
}
