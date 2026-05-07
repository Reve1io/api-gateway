package job

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type Queue struct {
	rdb *redis.Client
}

func NewQueue(rdb *redis.Client) *Queue {
	return &Queue{rdb: rdb}
}

func (q *Queue) Push(jobID string) error {
	ctx := context.Background()

	return q.rdb.LPush(
		ctx,
		"queue:search",
		jobID,
	).Err()
}

func (q *Queue) Pop() (string, error) {
	ctx := context.Background()

	res, err := q.rdb.BRPop(
		ctx,
		0,
		"queue:search",
	).Result()

	if err != nil {
		return "", err
	}

	return res[1], nil
}
