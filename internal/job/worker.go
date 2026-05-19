package job

import (
	"context"
	"log"
	"pricehub-api-gateway/internal/cache"
	"pricehub-api-gateway/internal/client"
	"pricehub-api-gateway/internal/logger"
	"pricehub-api-gateway/internal/model"
	"pricehub-api-gateway/internal/types"
	"pricehub-api-gateway/internal/utils"
	"time"

	"go.uber.org/zap"
)

type Worker struct {
	queue   *Queue
	repo    *Repository
	dynamic *client.DynamicClient
	cache   cache.Cache
}

func NewWorker(
	queue *Queue,
	repo *Repository,
	dynamic *client.DynamicClient,
	cache cache.Cache,
) *Worker {
	return &Worker{
		queue:   queue,
		repo:    repo,
		dynamic: dynamic,
		cache:   cache,
	}
}

func (w *Worker) Start(workers int) {
	jobs := make(chan string, workers)

	for i := 0; i < workers; i++ {
		go w.workerLoop(jobs)
	}

	for {
		jobID, err := w.queue.Pop()
		if err != nil {
			continue
		}

		jobs <- jobID
	}
}

func (w *Worker) workerLoop(jobs chan string) {
	for jobID := range jobs {
		w.process(jobID)
	}
}

func (w *Worker) process(jobID string) {
	job, err := w.repo.Get(jobID)
	if err != nil {
		return
	}

	logger.L.Info("worker picked job",
		zap.Any("job_id", jobID),
	)

	job.Status = StatusProcessing

	_ = w.repo.Save(job)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	logger.L.Info("calling dynamic service",
		zap.Any("job_id", job.ID),
		zap.Any("items_count", len(job.Items)),
	)

	res, err := w.dynamic.Search(ctx, job.Items)

	if err != nil {
		job.Status = StatusPartial
		job.Errors = append(job.Errors, err.Error())

		_ = w.repo.Save(job)

		logger.L.Error("Failed getting response from dynamic-pricelists-ru service",
			zap.Any("row", res),
		)
		return
	}

	logger.L.Info("Response from dynamic-pricelists-ru service",
		zap.Any("row", res),
	)

	job.Data = append(job.Data, res...)

	job.Status = StatusCompleted
	job.Partial = false

	err = w.repo.Save(job)
	if err != nil {
		log.Println(err)
	}

	grouped := make(map[string][]model.Offer)

	for _, offer := range res {
		grouped[offer.RequestedMPN] =
			append(grouped[offer.RequestedMPN], offer)
	}

	for _, item := range job.Items {
		key := utils.BuildCacheKey(
			[]types.Item{item},
		)[0]

		if offers, ok := grouped[item.MPN]; ok {
			_ = w.cache.Set(
				key,
				offers,
				12*time.Hour,
			)
		}
	}
}
