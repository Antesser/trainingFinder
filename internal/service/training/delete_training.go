package training

import (
	"context"
	"fmt"
	"github.com/google/uuid"
)

func (t *trainingService) DeleteTraining(ctx context.Context, id uuid.UUID) error {
	err := t.repo.InTx(ctx, func(ctx context.Context) error {
		if err := t.repo.DeleteTraining(ctx, id); err != nil {
			return fmt.Errorf("delete training: %w", err)
		}
		idSlice := []uuid.UUID{id}
		if err := t.outboxRepo.DeleteOutboxItem(ctx, idSlice); err != nil {
			return fmt.Errorf("delete outbox item: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("create training (in tx): %w", err)
	}
	return nil
}
