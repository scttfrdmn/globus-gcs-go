package gcs

import (
	"context"
	"net/http"
	"net/url"
)

// ListStorageGateways returns all storage gateways on the endpoint.
func (c *Client) ListStorageGateways(ctx context.Context, opts *ListOptions) ([]StorageGateway, error) {
	return Collect(ctx, c.NewStorageGatewayPager(opts))
}

// NewStorageGatewayPager returns a [Pager] for iterating over storage gateways.
func (c *Client) NewStorageGatewayPager(opts *ListOptions) *Pager[StorageGateway] {
	return NewPager(func(ctx context.Context, marker string) (*ResultEnvelope[StorageGateway], error) {
		q := url.Values{}
		applyListOptions(q, opts)
		if marker != "" {
			q.Set("marker", marker)
		}
		var result ResultEnvelope[StorageGateway]
		if err := c.do(ctx, http.MethodGet, "/api/storage_gateways", q, nil, &result); err != nil {
			return nil, err
		}
		return &result, nil
	})
}

// GetStorageGateway returns a single storage gateway by ID.
func (c *Client) GetStorageGateway(ctx context.Context, gatewayID string) (*StorageGateway, error) {
	var result ResultEnvelope[StorageGateway]
	if err := c.do(ctx, http.MethodGet, "/api/storage_gateways/"+gatewayID, nil, nil, &result); err != nil {
		return nil, err
	}
	return first(&result)
}

// CreateStorageGateway creates a new storage gateway on the endpoint.
func (c *Client) CreateStorageGateway(ctx context.Context, gw *StorageGatewayCreate) (*StorageGateway, error) {
	if gw.DataType == "" {
		gw.DataType = "storage_gateway#1.0.0"
	}
	var result ResultEnvelope[StorageGateway]
	if err := c.do(ctx, http.MethodPost, "/api/storage_gateways", nil, gw, &result); err != nil {
		return nil, err
	}
	return first(&result)
}

// UpdateStorageGateway partially updates a storage gateway via PATCH.
func (c *Client) UpdateStorageGateway(ctx context.Context, gatewayID string, update *StorageGatewayUpdate) (*StorageGateway, error) {
	if update.DataType == "" {
		update.DataType = "storage_gateway#1.0.0"
	}
	var result ResultEnvelope[StorageGateway]
	if err := c.do(ctx, http.MethodPatch, "/api/storage_gateways/"+gatewayID, nil, update, &result); err != nil {
		return nil, err
	}
	return first(&result)
}

// DeleteStorageGateway removes a storage gateway from the endpoint.
// All collections attached to this gateway must be deleted first.
func (c *Client) DeleteStorageGateway(ctx context.Context, gatewayID string) error {
	return c.do(ctx, http.MethodDelete, "/api/storage_gateways/"+gatewayID, nil, nil, nil)
}
