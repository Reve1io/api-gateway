package client

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"pricehub-api-gateway/internal/logger"
	"time"

	"go.uber.org/zap"
)

type Client struct {
	http *http.Client
}

func NewClient(timeout time.Duration) *Client {
	return &Client{
		http: &http.Client{Timeout: timeout},
	}
}

func (c *Client) Post(ctx context.Context, url string, body interface{}, out interface{}) error {
	b, _ := json.Marshal(body)

	logger.L.Info("Request body",
		zap.String("row", string(b)),
	)

	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(b))
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		logger.L.Error("Failed sending request",
			zap.Error(err),
		)
		return err
	}
	defer resp.Body.Close()

	return json.NewDecoder(resp.Body).Decode(out)
}
