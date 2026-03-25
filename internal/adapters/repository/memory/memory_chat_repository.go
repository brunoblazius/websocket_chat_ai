package memory

import (
	"sync"

	"ws.com/internal/core/models"
)

type MemoryChatRepository struct {
	messages []models.Message
	mu       sync.Mutex
}

func NewMemoryChatRepository() *MemoryChatRepository {
	return &MemoryChatRepository{}
}

func (m *MemoryChatRepository) SaveMessage(msg models.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, msg)
	return nil
}

func (m *MemoryChatRepository) GetHistory() ([]models.Message, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]models.Message(nil), m.messages...), nil
}
