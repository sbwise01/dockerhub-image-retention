package dockerhub

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	httpClient *http.Client
	token      string
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string `json:"token"`
}

type tagsPage struct {
	Results []struct {
		Name string `json:"name"`
	} `json:"results"`
	Next *string `json:"next"`
}

func NewClient(username, password string) (*Client, error) {
	token, err := login(username, password)
	if err != nil {
		return nil, err
	}
	return &Client{
		httpClient: &http.Client{Timeout: 60 * time.Second},
		token:      token,
	}, nil
}

func login(username, password string) (string, error) {
	body, err := json.Marshal(loginRequest{Username: username, Password: password})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, "https://hub.docker.com/v2/users/login/", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("docker hub login failed: %s", strings.TrimSpace(string(msg)))
	}
	var parsed loginResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", err
	}
	if parsed.Token == "" {
		return "", fmt.Errorf("docker hub login returned empty token")
	}
	return parsed.Token, nil
}

func (c *Client) ListTags(ctx context.Context, repository string) ([]string, error) {
	namespace, name, err := splitRepository(repository)
	if err != nil {
		return nil, err
	}
	url := fmt.Sprintf("https://hub.docker.com/v2/repositories/%s/%s/tags/?page_size=100", namespace, name)
	tags := make([]string, 0)
	for url != "" {
		pageTags, next, err := c.listTagsPage(ctx, url)
		if err != nil {
			return nil, err
		}
		tags = append(tags, pageTags...)
		if next == nil || *next == "" {
			break
		}
		url = *next
	}
	return tags, nil
}

func (c *Client) listTagsPage(ctx context.Context, url string) ([]string, *string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(resp.Body)
		return nil, nil, fmt.Errorf("list tags failed (%d): %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	var page tagsPage
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		return nil, nil, err
	}
	tags := make([]string, 0, len(page.Results))
	for _, result := range page.Results {
		tags = append(tags, result.Name)
	}
	return tags, page.Next, nil
}

func (c *Client) DeleteTag(ctx context.Context, repository, tag string) error {
	namespace, name, err := splitRepository(repository)
	if err != nil {
		return err
	}
	url := fmt.Sprintf("https://hub.docker.com/v2/repositories/%s/%s/tags/%s/", namespace, name, tag)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("delete tag %q failed (%d): %s", tag, resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return nil
}

func splitRepository(repository string) (namespace, name string, err error) {
	parts := strings.Split(repository, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid repository %q", repository)
	}
	return parts[0], parts[1], nil
}
