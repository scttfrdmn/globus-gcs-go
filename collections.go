package gcs

import (
	"context"
	"net/http"
	"net/url"
)

// ListCollections returns all collections on the endpoint.
// Pass nil opts for defaults (all collections, no filter).
func (c *Client) ListCollections(ctx context.Context, opts *ListCollectionsOptions) ([]Collection, error) {
	return Collect(ctx, c.NewCollectionPager(opts))
}

// NewCollectionPager returns a [Pager] for iterating over collections.
func (c *Client) NewCollectionPager(opts *ListCollectionsOptions) *Pager[Collection] {
	return NewPager(func(ctx context.Context, marker string) (*ResultEnvelope[Collection], error) {
		q := url.Values{}
		if opts != nil {
			applyListOptions(q, &opts.ListOptions)
			if opts.StorageGatewayID != "" {
				q.Set("storage_gateway_id", opts.StorageGatewayID)
			}
			if opts.MappedCollectionID != "" {
				q.Set("mapped_collection_id", opts.MappedCollectionID)
			}
			if opts.CollectionType != "" {
				q.Add("filter[]", opts.CollectionType+"_collections")
			}
			if opts.IncludePrivatePolicies {
				q.Add("include[]", "private_policies")
			}
		}
		if marker != "" {
			q.Set("marker", marker)
		}
		var result ResultEnvelope[Collection]
		if err := c.do(ctx, http.MethodGet, "/api/collections", q, nil, &result); err != nil {
			return nil, err
		}
		return &result, nil
	})
}

// GetCollection returns a single collection by ID.
func (c *Client) GetCollection(ctx context.Context, collectionID string) (*Collection, error) {
	var result ResultEnvelope[Collection]
	if err := c.do(ctx, http.MethodGet, "/api/collections/"+collectionID, nil, nil, &result); err != nil {
		return nil, err
	}
	return first(&result)
}

// CreateCollection creates a new mapped or guest collection.
// Set create.CollectionType to [CollectionTypeMapped] or [CollectionTypeGuest].
func (c *Client) CreateCollection(ctx context.Context, create *CollectionCreate) (*Collection, error) {
	if create.DataType == "" {
		create.DataType = "collection#1.0.0"
	}
	var result ResultEnvelope[Collection]
	if err := c.do(ctx, http.MethodPost, "/api/collections", nil, create, &result); err != nil {
		return nil, err
	}
	return first(&result)
}

// UpdateCollection partially updates a collection via PATCH.
func (c *Client) UpdateCollection(ctx context.Context, collectionID string, update *CollectionUpdate) (*Collection, error) {
	if update.DataType == "" {
		update.DataType = "collection#1.0.0"
	}
	var result ResultEnvelope[Collection]
	if err := c.do(ctx, http.MethodPatch, "/api/collections/"+collectionID, nil, update, &result); err != nil {
		return nil, err
	}
	return first(&result)
}

// DeleteCollection removes a collection from the endpoint.
// Guest collections sharing this mapped collection are also deleted.
func (c *Client) DeleteCollection(ctx context.Context, collectionID string) error {
	return c.do(ctx, http.MethodDelete, "/api/collections/"+collectionID, nil, nil, nil)
}

// batchDeleteRequest is the request body for batch collection deletion.
type batchDeleteRequest struct {
	DataType      string   `json:"DATA_TYPE"`
	CollectionIDs []string `json:"collection_ids"`
}

// BatchDeleteCollections deletes multiple collections in a single request.
// Returns the number of collections successfully deleted.
func (c *Client) BatchDeleteCollections(ctx context.Context, collectionIDs []string) error {
	body := batchDeleteRequest{
		DataType:      "batch_delete_collections#1.0.0",
		CollectionIDs: collectionIDs,
	}
	return c.do(ctx, http.MethodPost, "/api/collections/batch_delete", nil, &body, nil)
}
