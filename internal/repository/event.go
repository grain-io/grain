package repository

import (
	"analytics/internal/entity"
	"context"
	"log/slog"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

type EventRepository struct {
	ch clickhouse.Conn
}

func NewEventRepository(ch clickhouse.Conn) *EventRepository {
	return &EventRepository{ch: ch}
}

func (r *EventRepository) Batch(ctx context.Context, events []*entity.Event) error {
	const q = `INSERT INTO events`

	batch, err := r.ch.PrepareBatch(ctx, q)
	if err != nil {
		return err
	}
	defer func(batch driver.Batch) {
		err = batch.Close()
		if err != nil {
			slog.Error("failed to close batch", "err", err)
		}
	}(batch)

	for _, event := range events {
		err = batch.AppendStruct(event)
		if err != nil {
			return err
		}
	}

	return batch.Send()
}
