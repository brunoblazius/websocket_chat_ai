package ports

import "context"

type MemoryRepository interface {
	SaveMessage(ctx context.Context, userID string, role string, content string) error
	GetHistory(ctx context.Context, userID string) ([]Message, error)
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
