package redisqueue

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/ports"
	"github.com/redis/go-redis/v9"
)

const (
	DefaultWordEnrichmentStream = "word_enrichment_jobs"
	DefaultWordEnrichmentGroup  = "word_enrichment_workers"
)

type WordEnrichmentQueue struct {
	client *redis.Client
	stream string
	group  string
}

type WordEnrichmentMessage struct {
	ID  string
	Job ports.WordEnrichmentJob
}

func NewClient(addr string) *redis.Client {
	return redis.NewClient(&redis.Options{Addr: addr})
}

func NewWordEnrichmentQueue(client *redis.Client, stream, group string) *WordEnrichmentQueue {
	if stream == "" {
		stream = DefaultWordEnrichmentStream
	}
	if group == "" {
		group = DefaultWordEnrichmentGroup
	}
	return &WordEnrichmentQueue{client: client, stream: stream, group: group}
}

func (q *WordEnrichmentQueue) EnsureGroup(ctx context.Context) error {
	err := q.client.XGroupCreateMkStream(ctx, q.stream, q.group, "0").Err()
	if err != nil && !isBusyGroup(err) {
		return fmt.Errorf("create redis stream group: %w", err)
	}
	return nil
}

func (q *WordEnrichmentQueue) EnqueueWordEnrichment(ctx context.Context, job ports.WordEnrichmentJob) error {
	if job.WordID == uuid.Nil {
		return nil
	}
	if err := q.client.XAdd(ctx, &redis.XAddArgs{
		Stream: q.stream,
		Values: map[string]any{
			"word_id": job.WordID.String(),
		},
	}).Err(); err != nil {
		return fmt.Errorf("enqueue word enrichment job: %w", err)
	}
	return nil
}

func (q *WordEnrichmentQueue) Read(ctx context.Context, consumer string, count int, block time.Duration) ([]WordEnrichmentMessage, error) {
	if consumer == "" {
		consumer = "worker"
	}
	if count <= 0 {
		count = 10
	}

	streams, err := q.client.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    q.group,
		Consumer: consumer,
		Streams:  []string{q.stream, ">"},
		Count:    int64(count),
		Block:    block,
	}).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, fmt.Errorf("read word enrichment jobs: %w", err)
	}

	messages := make([]WordEnrichmentMessage, 0)
	for _, stream := range streams {
		for _, message := range stream.Messages {
			wordIDRaw, ok := message.Values["word_id"].(string)
			if !ok {
				continue
			}
			wordID, err := uuid.Parse(wordIDRaw)
			if err != nil {
				continue
			}
			messages = append(messages, WordEnrichmentMessage{
				ID:  message.ID,
				Job: ports.WordEnrichmentJob{WordID: wordID},
			})
		}
	}
	return messages, nil
}

func (q *WordEnrichmentQueue) Ack(ctx context.Context, messageID string) error {
	if messageID == "" {
		return nil
	}
	if err := q.client.XAck(ctx, q.stream, q.group, messageID).Err(); err != nil {
		return fmt.Errorf("ack word enrichment job: %w", err)
	}
	return nil
}

func isBusyGroup(err error) bool {
	return err != nil && strings.Contains(err.Error(), "BUSYGROUP")
}
