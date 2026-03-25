package memory

import (
	"context"
	"encoding/json"
	"fmt"

	"ws.com/internal/core/ports"
	"ws.com/internal/infrastructure/db"
)

type RedisMemoryRepository struct {
	client *db.RedisClient
}

func NewRedisMemoryRepository(client *db.RedisClient) *RedisMemoryRepository {
	return &RedisMemoryRepository{client: client}
}

func (r *RedisMemoryRepository) SaveMessage(ctx context.Context, userID string, role string, content string) error {
	key := fmt.Sprintf("chat_history:%s", userID)

	msg := ports.Message{
		Role:    role,
		Content: content,
	}

	j, _ := json.Marshal(msg)

	return r.client.Client.RPush(ctx, key, j).Err()
}

func (r *RedisMemoryRepository) GetHistory(ctx context.Context, userID string) ([]ports.Message, error) {
	key := fmt.Sprintf("chat_history:%s", userID)
	raw, err := r.client.Client.LRange(ctx, key, 0, -1).Result()
	if err != nil {
		return nil, err
	}

	history := []ports.Message{}

	for _, item := range raw {
		var msg ports.Message
		json.Unmarshal([]byte(item), &msg)
		history = append(history, msg)
	}

	return history, nil
}
