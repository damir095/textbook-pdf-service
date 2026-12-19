package storage

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"textbook/internal/models"
)

type Cache struct{ Client *redis.Client }

func cacheKey(id string, n int32) string { return "doc:page:" + id + ":" + strconv.Itoa(int(n)) }

func (c Cache) Get(ctx context.Context, id string, n int32) *models.Page {
	data, err := c.Client.Get(ctx, cacheKey(id, n)).Bytes()
	if err != nil {
		return nil
	}
	var p models.Page
	if json.Unmarshal(data, &p) != nil || !p.Cleaned || p.Number != n {
		return nil
	}
	return &p
}

func (c Cache) Put(ctx context.Context, id string, p models.Page) {
	data, err := json.Marshal(p)
	if err == nil {
		c.Client.Set(ctx, cacheKey(id, p.Number), data, 10*time.Minute)
	}
}
