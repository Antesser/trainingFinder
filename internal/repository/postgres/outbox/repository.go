package outbox

import (
	"context"
	"fmt"
	"time"
	"github.com/google/uuid"

	"github.com/Antesser/trainingFinder/internal/metrics"
	"github.com/Antesser/trainingFinder/internal/model/outbox"
	model "github.com/Antesser/trainingFinder/internal/model/training"
	sq "github.com/Masterminds/squirrel"
	"github.com/georgysavva/scany/v2/pgxscan"
	"github.com/golangmonster/pgxtransactor"
)

type repository struct {
	pool *pgxtransactor.Pool
}

type outboxItem struct {
	ID           string    `db:"id"`
	Topic        string    `db:"topic"`
	Key          string    `db:"key"`
	MessageValue string    `db:"message_value"`
	CreatedAt    time.Time `db:"created_at"`
}

func New(pool *pgxtransactor.Pool) *repository {
	return &repository{pool: pool}
}

func (r *repository) CreateOutboxItem(ctx context.Context, item outbox.OutboxItem) error {
	qb := sq.Insert("outbox").
		Columns("message_value", "channel", "key").
		Values(item.Msg, item.Topic, item.Key).
		PlaceholderFormat(sq.Dollar)

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	if _, err = r.pool.Querier(ctx).Exec(ctx, query, args...); err != nil {
		return err
	}
	metrics.IncOutboxCounter(item.Topic)
	return nil
}

func (r *repository) ListOutboxItems(ctx context.Context, topic string, limit uint64) ([]outbox.OutboxItem, error) {
	qb := sq.Select("message_value", "channel", "key", "created_at").
		From("outbox").
		Where(sq.Eq{"topic": topic}).
		Limit(limit).
		PlaceholderFormat(sq.Dollar)

	query, args, err := qb.ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	var items []outboxItem
	err = pgxscan.Select(ctx, r.pool.Querier(ctx), &items, query, args...)
	if err != nil {
		return nil, fmt.Errorf("execute query: %w", err)
	}

	result := make([]outbox.OutboxItem, 0, len(items))
	for _, i := range items {
		result = append(result, outbox.OutboxItem{
			Msg:       i.MessageValue,
			Topic:     i.Topic,
			Key:       i.Key,
			CreatedAt: &i.CreatedAt,
		})
	}

	return result, nil
}

func (r *repository) DeleteOutboxItem(ctx context.Context, id []uuid.UUID) error {
	qb := sq.Delete("outbox").
		Where(sq.Eq{"key": id}).
		Suffix("RETURNING channel").
		PlaceholderFormat(sq.Dollar)

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	rows, err := r.pool.Querier(ctx).Query(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	var channels []string
	for rows.Next() {
		var channel string
		if err := rows.Scan(&channel); err != nil {
			return err
		}
		channels = append(channels, channel)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	if len(channels) == 0 {
		return model.ErrTrainingNotFound
	}

	metrics.DecOutboxCounter(channels)
	return nil
}