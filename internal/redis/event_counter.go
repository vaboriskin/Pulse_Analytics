package redis

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type EventCounter struct {
	client *redis.Client
	script *redis.Script
}

func NewEventCounter(client *redis.Client) *EventCounter {
	script := redis.NewScript(`
		if redis.call("EXISTS", KEYS[1]) == 1 then
			return 0
		end

		redis.call("SET", KEYS[1], "1", "EX", ARGV[1])

		local count = redis.call("INCR", KEYS[2])

		redis.call("EXPIRE", KEYS[2], ARGV[2])

		return count
	`)

	return &EventCounter{
		client: client,
		script: script,
	}
}

func (c *EventCounter) Increment(
	ctx context.Context,
	eventID string,
	eventName string,
) error {
	now := time.Now().UTC()
	minuteBucket := now.Unix() / 60

	deduplicationKey := fmt.Sprintf(
		"events:processed:%s",
		eventID,
	)

	counterKey := fmt.Sprintf(
		"events:count:%s:%d",
		eventName,
		minuteBucket,
	)

	const deduplicationTTL = 7 * 24 * time.Hour
	const counterTTL = 25 * time.Hour

	_, err := c.script.Run(
		ctx,
		c.client,
		[]string{
			deduplicationKey,
			counterKey,
		},
		int(deduplicationTTL.Seconds()),
		int(counterTTL.Seconds()),
	).Result()

	if err != nil {
		return fmt.Errorf("increment event counter: %w", err)
	}

	return nil
}

func (c *EventCounter) Get(ctx context.Context, key string) (string, error) {
	value, err := c.client.Get(ctx, key).Result()

	if err == redis.Nil {
		return "0", nil
	}

	if err != nil {
		return "", fmt.Errorf("get redis key: %w", err)
	}

	return value, nil
}

func (c *EventCounter) GetEventCount(
	ctx context.Context,
	eventName string,
	minutes int,
) (int64, error) {
	now := time.Now().UTC().Unix() / 60

	keys := make([]string, minutes)

	for i := 0; i < minutes; i++ {
		minuteBucket := now - int64(i)

		keys[i] = fmt.Sprintf(
			"events:count:%s:%d",
			eventName,
			minuteBucket,
		)
	}

	values, err := c.client.MGet(ctx, keys...).Result()
	if err != nil {
		return 0, fmt.Errorf("get event counts from Redis: %w", err)
	}

	var total int64

	for i, value := range values {
		// Если ключа нет в Redis, MGET возвращает nil.
		if value == nil {
			continue
		}

		countStr, ok := value.(string)
		if !ok {
			return 0, fmt.Errorf("unexpected Redis value type for key %s", keys[i])
		}

		count, err := strconv.ParseInt(countStr, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("parse event count for key %s: %w", keys[i], err)
		}

		total += count
	}

	return total, nil
}
