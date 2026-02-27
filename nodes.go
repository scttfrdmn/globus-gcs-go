package gcs

import (
	"context"
	"net/http"
	"net/url"
)

// ListNodes returns all nodes on the endpoint, collecting all pages.
func (c *Client) ListNodes(ctx context.Context) ([]Node, error) {
	return Collect(ctx, c.NewNodePager(nil))
}

// NewNodePager returns a [Pager] for iterating over nodes page by page.
func (c *Client) NewNodePager(opts *ListOptions) *Pager[Node] {
	return NewPager(func(ctx context.Context, marker string) (*ResultEnvelope[Node], error) {
		q := url.Values{}
		applyListOptions(q, opts)
		if marker != "" {
			q.Set("marker", marker)
		}
		var result ResultEnvelope[Node]
		if err := c.do(ctx, http.MethodGet, "/api/nodes", q, nil, &result); err != nil {
			return nil, err
		}
		return &result, nil
	})
}

// GetNode returns a single node by ID.
func (c *Client) GetNode(ctx context.Context, nodeID string) (*Node, error) {
	var result ResultEnvelope[Node]
	if err := c.do(ctx, http.MethodGet, "/api/nodes/"+nodeID, nil, nil, &result); err != nil {
		return nil, err
	}
	return first(&result)
}

// CreateNode registers a new node on the endpoint.
// This is the programmatic equivalent of `globus-connect-server node create`.
func (c *Client) CreateNode(ctx context.Context, node *NodeCreate) (*Node, error) {
	if node.DataType == "" {
		node.DataType = "node#1.0.0"
	}
	var result ResultEnvelope[Node]
	if err := c.do(ctx, http.MethodPost, "/api/nodes", nil, node, &result); err != nil {
		return nil, err
	}
	return first(&result)
}

// UpdateNode partially updates a node via PATCH.
// Only non-zero fields in update are applied.
func (c *Client) UpdateNode(ctx context.Context, nodeID string, update *NodeUpdate) (*Node, error) {
	if update.DataType == "" {
		update.DataType = "node#1.0.0"
	}
	var result ResultEnvelope[Node]
	if err := c.do(ctx, http.MethodPatch, "/api/nodes/"+nodeID, nil, update, &result); err != nil {
		return nil, err
	}
	return first(&result)
}

// ReplaceNode fully replaces a node via PUT.
func (c *Client) ReplaceNode(ctx context.Context, nodeID string, node *NodeCreate) (*Node, error) {
	if node.DataType == "" {
		node.DataType = "node#1.0.0"
	}
	var result ResultEnvelope[Node]
	if err := c.do(ctx, http.MethodPut, "/api/nodes/"+nodeID, nil, node, &result); err != nil {
		return nil, err
	}
	return first(&result)
}

// DeleteNode removes a node from the endpoint.
// This is the programmatic equivalent of `globus-connect-server node delete NODE_ID`.
//
// Note: this removes the node registration from the endpoint but does not stop
// GCS services running on the instance. Run `globus-connect-server node cleanup`
// on the instance for a full local teardown.
func (c *Client) DeleteNode(ctx context.Context, nodeID string) error {
	return c.do(ctx, http.MethodDelete, "/api/nodes/"+nodeID, nil, nil, nil)
}
