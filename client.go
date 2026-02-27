package gcs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Client is a GCS Manager API client. Create one with [NewClient].
type Client struct {
	baseURL    string
	authorizer Authorizer
	httpClient *http.Client
}

// do executes an HTTP request against the GCS Manager API.
//
// path should begin with "/api/", e.g. "/api/nodes".
// query may be nil. reqBody and respBody may be nil.
// On HTTP errors (4xx, 5xx), a *GCSError is returned.
func (c *Client) do(ctx context.Context, method, path string, query url.Values, reqBody, respBody any) error {
	// Build URL: baseURL already ends with /api/ — strip leading /api/ from path
	// to avoid doubling, then join.
	trimmed := strings.TrimPrefix(path, "/api/")
	trimmed = strings.TrimPrefix(trimmed, "/")
	u := c.baseURL + trimmed
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	// Marshal request body.
	var bodyReader io.Reader
	if reqBody != nil {
		b, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("gcs: marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, bodyReader)
	if err != nil {
		return fmt.Errorf("gcs: build request: %w", err)
	}
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")

	// Inject authorization.
	authHeader, err := c.authorizer.GetAuthorizationHeader(ctx)
	if err != nil {
		return fmt.Errorf("gcs: get auth header: %w", err)
	}
	req.Header.Set("Authorization", authHeader)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("gcs: http: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("gcs: read response: %w", err)
	}

	// Error response.
	if resp.StatusCode >= 400 {
		gcsErr := &GCSError{StatusCode: resp.StatusCode, RawBody: body}
		// Try to parse the error envelope.
		var env struct {
			Code    string `json:"code"`
			Message string `json:"message"`
			Detail  any    `json:"detail"`
		}
		if json.Unmarshal(body, &env) == nil {
			gcsErr.Code = env.Code
			gcsErr.Message = env.Message
		}
		if gcsErr.Message == "" {
			gcsErr.Message = http.StatusText(resp.StatusCode)
		}
		return gcsErr
	}

	// No content or caller doesn't want the response.
	if respBody == nil || resp.StatusCode == http.StatusNoContent || len(body) == 0 {
		return nil
	}

	if err := json.Unmarshal(body, respBody); err != nil {
		return fmt.Errorf("gcs: unmarshal response: %w", err)
	}
	return nil
}
