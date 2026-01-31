package buffer

import (
	"context"
	"ingestor/internal/domain"
	"time"
)

type Batcher struct {
	batchSize    int
	batchTimeout time.Duration
	inputChan    <-chan domain.Event
	outputChan   chan<- []domain.Event
}

func NewBatcher(batchSize int, batchTimeout time.Duration, input <-chan domain.Event, output chan<- []domain.Event) *Batcher {
	return &Batcher{
		batchSize:    batchSize,
		batchTimeout: batchTimeout,
		inputChan:    input,
		outputChan:   output,
	}
}

func (b *Batcher) Start(ctx context.Context) {
	ticker := time.NewTicker(b.batchTimeout)
	defer ticker.Stop()

	var batch []domain.Event

	for {
		select {
		case <-ctx.Done():
			// Flush remaining
			if len(batch) > 0 {
				b.outputChan <- batch
			}
			close(b.outputChan) // Signal processors to stop
			return

		case event := <-b.inputChan:
			batch = append(batch, event)
			if len(batch) >= b.batchSize {
				b.outputChan <- batch
				batch = make([]domain.Event, 0, b.batchSize)
				ticker.Reset(b.batchTimeout)
			}

		case <-ticker.C:
			if len(batch) > 0 {
				b.outputChan <- batch
				batch = make([]domain.Event, 0, b.batchSize)
			}
		}
	}
}
