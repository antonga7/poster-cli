package movie

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	APIKey  string
	baseURL string
	client  *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		APIKey:  apiKey,
		baseURL: "https://www.omdbapi.com/?",
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) GetMovie(param url.Values) (*Movie, error) {
	param.Set("apikey", c.APIKey)
	URLMovie := c.baseURL + param.Encode()

	resp, err := http.Get(URLMovie)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad status: %s", resp.Status)
	}
	var movie Movie
	if err := json.NewDecoder(resp.Body).Decode(&movie); err != nil {
		return nil, fmt.Errorf("decode error: %w", err)
	}
	if movie.Response != "True" {
		return nil, fmt.Errorf("OMDb error: %s", movie.Error)
	}

	return &movie, nil
}
