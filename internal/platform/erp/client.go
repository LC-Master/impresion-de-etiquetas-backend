package erp

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	Client *http.Client
}

func NewClient() *Client {
	return &Client{
		Client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func Get[T any](c *Client, url string) (T, error) {
	var result T

	res, err := c.Client.Get(url)
	if err != nil {
		return result, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return result, fmt.Errorf("status code not 200: %d", res.StatusCode)
	}

	if err := json.UnmarshalRead(res.Body, &result); err != nil {
		return result, err
	}

	return result, nil
}

func GetBytes(c *Client, url string) ([]byte, error) {
	res, err := c.Client.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status code not 200: %d", res.StatusCode)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	return data, nil
}
