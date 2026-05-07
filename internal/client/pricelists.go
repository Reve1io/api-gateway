package client

import (
	"api-gateway/internal/config"
	"api-gateway/internal/model"
	"api-gateway/internal/types"
	"api-gateway/internal/utils"
	"context"
	"time"
)

type DBClient struct {
	client *Client
	url    string
}

func NewDBClient(cfg config.Config) *DBClient {
	return &DBClient{
		client: NewClient(1 * time.Second),
		url:    cfg.Pricelists + "/api/v1/search",
	}
}

func (c *DBClient) Search(ctx context.Context, items []types.Item) ([]model.Offer, error) {
	req := map[string]interface{}{
		"mapping": map[string]string{"0": "partNumber", "1": "quantity"},
		"data":    utils.BuildBatchData(items),
		"mode":    "full",
	}

	var resp []model.Offer

	err := c.client.Post(ctx, c.url, req, &resp)
	if err != nil {
		return nil, err
	}

	for i := range resp {
		resp[i].Source = resp[i].Supplier
	}

	return resp, err
}
