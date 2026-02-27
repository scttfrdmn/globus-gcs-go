package gcs

import (
	"context"
	"net/http"
)

// GetEndpoint returns the endpoint's configuration.
func (c *Client) GetEndpoint(ctx context.Context) (*Endpoint, error) {
	var result ResultEnvelope[Endpoint]
	if err := c.do(ctx, http.MethodGet, "/api/endpoint", nil, nil, &result); err != nil {
		return nil, err
	}
	return first(&result)
}

// UpdateEndpoint updates endpoint fields with a partial PATCH.
// Only non-zero fields in update are sent to the server.
// Set update.DataType to override the default "endpoint#1.0.0".
func (c *Client) UpdateEndpoint(ctx context.Context, update *EndpointUpdate) (*Endpoint, error) {
	if update.DataType == "" {
		update.DataType = "endpoint#1.0.0"
	}
	var result ResultEnvelope[Endpoint]
	if err := c.do(ctx, http.MethodPatch, "/api/endpoint", nil, update, &result); err != nil {
		return nil, err
	}
	return first(&result)
}

// DeleteEndpoint permanently removes the endpoint from Globus.
// This is the programmatic equivalent of `globus-connect-server endpoint cleanup`.
//
// WARNING: This is irreversible. The endpoint's deployment key, node identities,
// collections, and storage gateways are all deleted. The endpoint UUID is released.
func (c *Client) DeleteEndpoint(ctx context.Context) error {
	body := map[string]string{"DATA_TYPE": "endpoint_cleanup#1.0.0"}
	return c.do(ctx, http.MethodPost, "/api/endpoint/cleanup", nil, body, nil)
}
