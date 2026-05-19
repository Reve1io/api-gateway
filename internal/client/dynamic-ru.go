package client

import (
	"context"
	"pricehub-api-gateway/internal/config"
	"pricehub-api-gateway/internal/model"
	"pricehub-api-gateway/internal/types"
	"pricehub-api-gateway/internal/utils"
	"time"
)

type DynamicClient struct {
	client *Client
	url    string
}

func NewDynamicClient(cfg config.Config) *DynamicClient {

	return &DynamicClient{
		client: NewClient(30 * time.Second),
		url:    cfg.DynamicURL + "/api/v1/ru/process",
	}
}

func (c *DynamicClient) Search(ctx context.Context, items []types.Item) ([]model.Offer, error) {
	req := map[string]interface{}{
		"mapping": map[string]string{"0": "partNumber", "1": "quantity"},
		"data":    utils.BuildBatchData(items),
		"mode":    "full",
	}

	var resp struct {
		Data []model.Offer `json:"data"`
	}

	err := c.client.Post(ctx, c.url, req, &resp)
	if err != nil {
		return nil, err
	}

	for i := range resp.Data {
		resp.Data[i].Source = resp.Data[i].SellerName
	}

	return resp.Data, nil
}
