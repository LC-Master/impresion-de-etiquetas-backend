package erp

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
)

func GetWithContext[T any](ctx context.Context, c *Client, targetURL string) (T, error) {
	var result T

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return result, err
	}

	res, err := c.Client.Do(req)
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
