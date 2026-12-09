package training

import (
	"context"

	model "github.com/Antesser/trainingFinder/internal/model/training"
	"github.com/google/uuid"
)

type trainingService interface {
	CreateTraining(ctx context.Context, training *model.Training) error
	GetTraining(ctx context.Context, id string) (*model.Training, error)
	UpdateTraining(ctx context.Context, updateTraining model.UpdateTrainingRequest) error
	DeleteTraining(ctx context.Context, id uuid.UUID) error
	ListTrainings(ctx context.Context, request model.ListTrainingRequest) (model.ListTrainingResponse, error)
}
