package app

import (
	"encoding/json"
	"time"

	"ws.com/internal/infrastructure/db"
)

type RedisMemory struct {
	redis    *db.RedisClient
	maxItems int64
}

func NewRedisMemory(redis *db.RedisClient, maxItems int64) *RedisMemory {
	return &RedisMemory{redis: redis, maxItems: maxItems}
}

type MemoryItem struct {
	Role    string    `json:"role"`
	Content string    `json:"content"`
	Time    time.Time `json:"time"`
}

func (m *RedisMemory) key(userID string) string {
	return "memory:" + userID
}

func (m *RedisMemory) Add(userID string, role, content string) {
	item := MemoryItem{Role: role, Content: content, Time: time.Now()}

	bytes, _ := json.Marshal(item)
	m.redis.Client.LPush(db.Ctx, m.key(userID), bytes)

	m.redis.Client.LTrim(db.Ctx, m.key(userID), 0, m.maxItems-1)
}

func (m *RedisMemory) Get(userID string) []MemoryItem {
	list, err := m.redis.Client.LRange(db.Ctx, m.key(userID), 0, m.maxItems).Result()
	if err != nil {
		return nil
	}

	items := make([]MemoryItem, 0, len(list))

	for _, raw := range list {
		var msg MemoryItem
		if err := json.Unmarshal([]byte(raw), &msg); err == nil {
			items = append(items, msg)
		}
	}

	reverse(items)

	return items
}

func reverse[T any](s []T) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}
