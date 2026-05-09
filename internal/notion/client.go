package notion

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	baseURL       = "https://api.notion.com/v1"
	notionVersion = "2022-06-28"
)

type Client struct {
	token      string
	httpClient *http.Client
	baseURL    string
}

func NewClient(token string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{token: token, httpClient: httpClient, baseURL: baseURL}
}

func (c *Client) QueryDatabase(ctx context.Context, databaseID string, payload map[string]any) (QueryDatabaseResponse, error) {
	var resp QueryDatabaseResponse
	if err := c.do(ctx, http.MethodPost, "/databases/"+databaseID+"/query", payload, &resp); err != nil {
		return QueryDatabaseResponse{}, err
	}
	return resp, nil
}

func (c *Client) QueryDatabaseWithFilter(ctx context.Context, databaseID string, filter map[string]any) (QueryDatabaseResponse, error) {
	payload := map[string]any{}
	if len(filter) > 0 {
		payload["filter"] = filter
	}
	return c.QueryDatabase(ctx, databaseID, payload)
}

func (c *Client) CreatePage(ctx context.Context, databaseID string, properties map[string]any, children []map[string]any) (map[string]any, error) {
	var resp map[string]any
	req := CreatePageRequest{
		Parent:     map[string]any{"database_id": databaseID},
		Properties: properties,
		Children:   children,
	}
	if err := c.do(ctx, http.MethodPost, "/pages", req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *Client) UpdatePage(ctx context.Context, pageID string, properties map[string]any) (map[string]any, error) {
	var resp map[string]any
	if err := c.do(ctx, http.MethodPatch, "/pages/"+pageID, UpdatePageRequest{Properties: properties}, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	if strings.TrimSpace(c.token) == "" {
		return fmt.Errorf("%w: missing notion.token in config", ErrNotionNotConfigured)
	}

	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Notion-Version", notionVersion)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if err != nil {
			return err
		}
		return APIError{StatusCode: resp.StatusCode, Body: string(data)}
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if out == nil || len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, out)
}
