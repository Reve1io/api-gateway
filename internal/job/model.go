package job

import (
	"pricehub-api-gateway/internal/model"
	"pricehub-api-gateway/internal/types"
	"time"
)

type Status string

const (
	StatusPending    Status = "PENDING"
	StatusProcessing Status = "PROCESSING"
	StatusCompleted  Status = "COMPLETED"
	StatusFailed     Status = "FAILED"
	StatusPartial    Status = "PARTIAL"
)

type SearchJob struct {
	ID string `json:"id"`

	Status Status `json:"status"`

	Partial bool `json:"partial"`

	Items []types.Item `json:"items"`

	Data []model.Offer `json:"data"`

	Errors []string `json:"errors"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
