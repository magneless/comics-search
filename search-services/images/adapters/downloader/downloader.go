package downloader

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"comics-search/closers"
)

type Client struct {
	log    *slog.Logger
	client http.Client
}

func NewClient(log *slog.Logger, timeout time.Duration) *Client {
	return &Client{
		log:    log,
		client: http.Client{Timeout: timeout},
	}
}

func (c *Client) Download(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		c.log.Error("failed to create request", slog.String("url", url), slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		c.log.Error("failed to download image", slog.String("url", url), slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer closers.CloseOrLog(resp.Body, c.log)

	if resp.StatusCode != http.StatusOK {
		c.log.Warn("bad status code received", slog.String("url", url), slog.Int("status", resp.StatusCode))
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		c.log.Error("failed to read response body", slog.String("url", url), slog.String("error", err.Error()))
		return nil, fmt.Errorf("failed to read body: %w", err)
	}

	c.log.Debug("image downloaded successfully", slog.String("url", url), slog.Int("size_bytes", len(data)))

	return data, nil
}
