//go:build integration

package redis

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

func TestEventCounter_IncrementAndDeduplicate(t *testing.T) {
	ctx := context.Background()

	client := goredis.NewClient(&goredis.Options{
		Addr: "localhost:6379",
	})
	defer client.Close()

	if err := client.Ping(ctx).Err(); err != nil {
		t.Fatalf("connect to Redis: %v", err)
	}

	counter := NewEventCounter(client)

	eventName := "integration_" + uuid.NewString()
	eventID := uuid.NewString()

	deduplicationKey := fmt.Sprintf(
		"events:processed:%s",
		eventID,
	)

	t.Cleanup(func() {
		keys, err := client.Keys(ctx, "events:count:"+eventName+":*").Result()
		if err == nil && len(keys) > 0 {
			client.Del(ctx, keys...)
		}
		client.Del(ctx, deduplicationKey)
	})

	// First processing should increment the counter.
	if err := counter.Increment(ctx, eventID, eventName); err != nil {
		t.Fatalf("first increment: %v", err)
	}

	// Repeated event should not increment the counter again.
	if err := counter.Increment(ctx, eventID, eventName); err != nil {
		t.Fatalf("duplicate increment: %v", err)
	}

	keys, err := client.Keys(
		ctx,
		"events:count:"+eventName+":*",
	).Result()

	if err != nil {
		t.Fatalf("find counter keys: %v", err)
	}

	if len(keys) != 1 {
		t.Fatalf("expected 1 counter key, got %d", len(keys))
	}

	count, err := client.Get(ctx, keys[0]).Int()
	if err != nil {
		t.Fatalf("get counter: %v", err)
	}

	if count != 1 {
		t.Fatalf("expected counter to be 1 after duplicate, got %d", count)
	}

	// A different event ID should increment the same minute bucket.
	if err := counter.Increment(ctx, uuid.NewString(), eventName); err != nil {
		t.Fatalf("increment another event: %v", err)
	}

	count, err = client.Get(ctx, keys[0]).Int()
	if err != nil {
		t.Fatalf("get updated counter: %v", err)
	}

	if count != 2 {
		t.Fatalf("expected counter to be 2, got %d", count)
	}

	// Counter should have an expiration time.
	ttl, err := client.TTL(ctx, keys[0]).Result()
	if err != nil {
		t.Fatalf("get counter TTL: %v", err)
	}

	if ttl <= 0 || ttl > 25*time.Hour {
		t.Fatalf("unexpected counter TTL: %v", ttl)
	}
}
