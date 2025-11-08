package axway

import (
	"net/http"
	"net/url"
)

const (
	Version = "1.0.0"
)

type Client struct {
	client *http.Client

	BaseURL *url.URL

	UserAgent string
}

func (c *Client) Client() *http.Client {
	return nil
}
