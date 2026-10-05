package service

import (
	"analytics/internal/entity"
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

const defaultFlushTimeout = 10 * time.Second

var ErrBatcherClosed = errors.New("batcher is closed")

type EventRepository interface {
	Batch(ctx context.Context, events []*entity.Event) error
}

type Batcher interface {
	Add(event *entity.Event) error
	Start()
	Close(ctx context.Context) error
}

type batcher struct {
	eventRepo EventRepository
	size      int
	interval  time.Duration

	// flushCh сигнализирует писателю, что буфер заполнен. Ёмкость 1: повторные
	// сигналы, пока писатель занят записью, схлопываются в один.
	flushCh chan struct{}
	stopCh  chan struct{}
	done    chan struct{}

	mu      sync.Mutex
	events  []*entity.Event
	started bool
	closed  bool
}

func NewBatcher(eventRepo EventRepository, size int, interval time.Duration) Batcher {
	if size <= 0 {
		size = 1
	}
	if interval <= 0 {
		interval = time.Second
	}

	return &batcher{
		eventRepo: eventRepo,
		size:      size,
		interval:  interval,
		flushCh:   make(chan struct{}, 1),
		stopCh:    make(chan struct{}),
		done:      make(chan struct{}),
		events:    make([]*entity.Event, 0, size),
	}
}

// Start запускает фоновую горутину — единственного писателя в репозиторий.
// Повторные вызовы игнорируются.
func (b *batcher) Start() {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.started || b.closed {
		return
	}
	b.started = true

	go b.run()
}

// Close перестаёт принимать события, дожидается завершения писателя
// и сбрасывает остаток буфера. Повторные вызовы возвращают nil.
func (b *batcher) Close(ctx context.Context) error {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return nil
	}
	b.closed = true
	started := b.started
	b.mu.Unlock()

	if started {
		close(b.stopCh)
		select {
		case <-b.done:
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	// Писатель уже остановлен, а Add отклоняет новые события,
	// поэтому финальный сброс безопасен.
	return b.flush(ctx)
}

// Add буферизует событие и, если буфер заполнен, сигнализирует писателю о сбросе.
// В репозиторий не пишет и не блокируется на I/O.
func (b *batcher) Add(event *entity.Event) error {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return ErrBatcherClosed
	}
	b.events = append(b.events, event)
	full := len(b.events) >= b.size
	b.mu.Unlock()

	if full {
		select {
		case b.flushCh <- struct{}{}:
		default:
		}
	}

	return nil
}

// run сбрасывает события по заполнению буфера и раз в interval до вызова Close.
func (b *batcher) run() {
	defer close(b.done)

	ticker := time.NewTicker(b.interval)
	defer ticker.Stop()

	for {
		select {
		case <-b.stopCh:
			return
		case <-b.flushCh:
			b.flushWithTimeout()
			ticker.Reset(b.interval)
		case <-ticker.C:
			b.flushWithTimeout()
		}
	}
}

func (b *batcher) flushWithTimeout() {
	ctx, cancel := context.WithTimeout(context.Background(), defaultFlushTimeout)
	defer cancel()

	if err := b.flush(ctx); err != nil {
		slog.Error("failed to flush events", "err", err)
	}
}

func (b *batcher) flush(ctx context.Context) error {
	b.mu.Lock()
	events := b.swap()
	b.mu.Unlock()

	if len(events) == 0 {
		return nil
	}

	return b.eventRepo.Batch(ctx, events)
}

// swap забирает текущий буфер и заменяет его новым. Вызывать под b.mu.
func (b *batcher) swap() []*entity.Event {
	events := b.events
	b.events = make([]*entity.Event, 0, b.size)
	return events
}
