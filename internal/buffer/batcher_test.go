package buffer

import (
	"context"
	"ingestor/internal/domain"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestBatcher_SizeFlush(t *testing.T) {
	input := make(chan domain.Event, 10)
	output := make(chan []domain.Event, 10)
	batchSize := 5
	// Long timeout so size triggers first
	timeout := 5 * time.Second

	b := NewBatcher(batchSize, timeout, input, output)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go b.Start(ctx)

	// Send batchSize events
	for i := 0; i < batchSize; i++ {
		input <- domain.Event{ID: uuid.New().String()}
	}

	select {
	case batch := <-output:
		if len(batch) != batchSize {
			t.Errorf("expected batch size %d, got %d", batchSize, len(batch))
		}
	case <-time.After(1 * time.Second):
		t.Fatal("timeout waiting for batch flush by size")
	}
}

func TestBatcher_TimeFlush(t *testing.T) {
	input := make(chan domain.Event, 10)
	output := make(chan []domain.Event, 10)
	batchSize := 10
	timeout := 100 * time.Millisecond

	b := NewBatcher(batchSize, timeout, input, output)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go b.Start(ctx)

	// Send only 1 event
	input <- domain.Event{ID: uuid.New().String()}

	select {
	case batch := <-output:
		if len(batch) != 1 {
			t.Errorf("expected batch size 1, got %d", len(batch))
		}
	case <-time.After(1 * time.Second):
		t.Fatal("timeout waiting for batch flush by time")
	}
}
