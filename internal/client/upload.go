package client

import (
	"api-gateway/internal/config"
	"context"
	"time"
)

type UploadClient struct {
	client *Client
	url    string
}

func (c *UploadClient) Upload(
	ctx context.Context,
	payload interface{},
	dest interface{},
) error {

	return c.client.Post(
		ctx,
		c.url,
		payload,
		dest,
	)
}

func NewUploadClient(cfg config.Config) *UploadClient {
	return &UploadClient{
		client: NewClient(30 * time.Second),
		url:    cfg.Pricelists + "/api/v1/upload",
	}
}
