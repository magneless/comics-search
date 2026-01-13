package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"comics-search/closers"
	"comics-search/frontend/core"
)

type Client struct {
	log     *slog.Logger
	client  *http.Client
	baseURL *url.URL
}

func NewClient(urlString string, log *slog.Logger) (*Client, error) {
	baseURL, err := url.Parse(urlString)
	if err != nil {
		return nil, err
	}
	return &Client{
		log:     log,
		client:  &http.Client{Timeout: 15 * time.Second},
		baseURL: baseURL,
	}, nil
}

func (c *Client) Search(ctx context.Context, limit, phrase string) (core.SearchResponse, error) {
	u := *c.baseURL
	u.Path = "api/isearch"

	query := u.Query()
	query.Set("limit", limit)
	query.Set("phrase", phrase)

	u.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		c.log.Error("failed to create request", "error", err)
		return core.SearchResponse{}, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		c.log.Error("failed to do request", "error", err)
		return core.SearchResponse{}, err
	}
	defer closers.CloseOrLog(resp.Body, c.log)

	var searchResp core.SearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
		c.log.Error("failed to decode response", "error", err)
		return core.SearchResponse{}, err
	}

	return searchResp, nil
}

func (c *Client) GetImage(ctx context.Context, id int) (core.ComicsImage, error) {
	u := *c.baseURL
	u.Path = "api/image"

	query := u.Query()
	query.Set("id", strconv.Itoa(id))

	u.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		c.log.Error("failed to create request", "error", err)
		return core.ComicsImage{}, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		c.log.Error("failed to do request", "error", err)
		return core.ComicsImage{}, err
	}
	defer closers.CloseOrLog(resp.Body, c.log)

	var comicsImage core.ComicsImage
	if err := json.NewDecoder(resp.Body).Decode(&comicsImage); err != nil {
		c.log.Error("failed to decode response", "error", err)
		return core.ComicsImage{}, err
	}

	return comicsImage, nil
}

func (c *Client) Login(ctx context.Context, name, password string) (string, error) {
	u := *c.baseURL
	u.Path = "api/login"

	reqBody := core.LoginRequest{Name: name, Password: password}
	bodyBytes, _ := json.Marshal(reqBody)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer closers.CloseOrLog(resp.Body, c.log)

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("login failed with status: %d", resp.StatusCode)
	}

	tokenBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(tokenBytes), nil
}

func (c *Client) GetStats(ctx context.Context) (core.UpdateStats, error) {
	u := *c.baseURL
	u.Path = "api/db/stats"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return core.UpdateStats{}, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return core.UpdateStats{}, err
	}
	defer closers.CloseOrLog(resp.Body, c.log)

	var stats core.UpdateStats
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		return core.UpdateStats{}, err
	}
	return stats, nil
}

func (c *Client) GetStatus(ctx context.Context) (core.UpdateStatus, error) {
	u := *c.baseURL
	u.Path = "api/db/status"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return core.UpdateStatus{}, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return core.UpdateStatus{}, err
	}
	defer closers.CloseOrLog(resp.Body, c.log)

	var status core.UpdateStatus
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return core.UpdateStatus{}, err
	}
	return status, nil
}

func (c *Client) UpdateDB(ctx context.Context, token string) error {
	u := *c.baseURL
	u.Path = "api/db/update"

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", token)

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer closers.CloseOrLog(resp.Body, c.log)

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("update failed: %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) ClearDB(ctx context.Context, token string) error {
	u := *c.baseURL
	u.Path = "api/db"

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, u.String(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", token)

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer closers.CloseOrLog(resp.Body, c.log)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("delete failed: %d", resp.StatusCode)
	}
	return nil
}
