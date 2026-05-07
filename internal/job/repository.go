package job

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

type Repository struct {
	rdb *redis.Client
}

func NewRepository(rdb *redis.Client) *Repository {
	return &Repository{rdb: rdb}
}

func (r *Repository) Save(job *SearchJob) error {
	ctx := context.Background()

	job.UpdatedAt = time.Now()

	b, err := json.Marshal(job)
	if err != nil {
		return err
	}

	return r.rdb.Set(
		ctx,
		"job:"+job.ID,
		b,
		30*time.Minute,
	).Err()
}

func (r *Repository) Get(id string) (*SearchJob, error) {
	ctx := context.Background()

	val, err := r.rdb.Get(ctx, "job:"+id).Result()
	if err != nil {
		return nil, err
	}

	var job SearchJob

	err = json.Unmarshal([]byte(val), &job)
	if err != nil {
		return nil, err
	}

	return &job, nil
}
