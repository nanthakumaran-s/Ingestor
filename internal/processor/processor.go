package processor

import (
	"context"
	"ingestor/internal/domain"
	"ingestor/internal/monitor"
	"sync"
	"time"

	lru "github.com/hashicorp/golang-lru/v2"
)

type Processor struct {
	workerCount int
	jobQueue    <-chan []domain.Event
	dedupCache  *lru.Cache[string, bool]
	wg          sync.WaitGroup
}

func NewProcessor(workerCount int, jobQueue <-chan []domain.Event) (*Processor, error) {
	// LRU Cache for deduplication (simulated idempotent store)
	// Cache size arbitrarily large for demo
	cache, err := lru.New[string, bool](100000)
	if err != nil {
		return nil, err
	}

	return &Processor{
		workerCount: workerCount,
		jobQueue:    jobQueue,
		dedupCache:  cache,
	}, nil
}

func (p *Processor) Start(ctx context.Context) {
	for i := 0; i < p.workerCount; i++ {
		p.wg.Add(1)
		go p.worker(ctx)
	}
}

func (p *Processor) worker(ctx context.Context) {
	defer p.wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case batch, ok := <-p.jobQueue:
			if !ok {
				return
			}
			p.processBatch(batch)
		}
	}
}

func (p *Processor) processBatch(batch []domain.Event) {
	processedCount := int64(0)
	for _, event := range batch {
		if p.isDuplicate(event.ID) {
			continue
		}
		// Simulate processing/sending latency
		time.Sleep(10 * time.Millisecond)
		processedCount++
	}
	monitor.IncEventsProcessed(processedCount)
	monitor.IncBatchesFlushed(1)
}

func (p *Processor) isDuplicate(id string) bool {
	if p.dedupCache.Contains(id) {
		return true
	}
	p.dedupCache.Add(id, true)
	return false
}

func (p *Processor) Stop() {
	p.wg.Wait()
}
