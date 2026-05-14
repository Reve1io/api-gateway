package job

import (
	"pricehub-api-gateway/internal/logger"
	"pricehub-api-gateway/internal/model"
	"pricehub-api-gateway/internal/types"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type Service struct {
	repo  *Repository
	queue *Queue
}

func NewService(
	repo *Repository,
	queue *Queue,
) *Service {
	return &Service{
		repo:  repo,
		queue: queue,
	}
}

func (s *Service) Create(
	items []types.Item,
	data []model.Offer,
) (*SearchJob, error) {

	job := &SearchJob{
		ID:        uuid.NewString(),
		Status:    StatusPending,
		Partial:   true,
		Items:     items,
		Data:      data,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := s.repo.Save(job)
	if err != nil {
		return nil, err
	}

	err = s.queue.Push(job.ID)
	if err != nil {
		return nil, err
	}

	logger.L.Info("Job pushed to queue",
		zap.Any("job id", job.ID),
	)

	return job, nil
}

func (s *Service) Get(id string) (*SearchJob, error) {
	return s.repo.Get(id)
}
