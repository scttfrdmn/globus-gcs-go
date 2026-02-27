package gcs

import (
	"context"
	"net/http"
	"net/url"
)

// ListRoles returns all role assignments on the endpoint (and optionally a collection).
func (c *Client) ListRoles(ctx context.Context, opts *ListRolesOptions) ([]Role, error) {
	return Collect(ctx, c.NewRolePager(opts))
}

// NewRolePager returns a [Pager] for iterating over roles.
func (c *Client) NewRolePager(opts *ListRolesOptions) *Pager[Role] {
	return NewPager(func(ctx context.Context, marker string) (*ResultEnvelope[Role], error) {
		q := url.Values{}
		if opts != nil {
			applyListOptions(q, &opts.ListOptions)
			if opts.CollectionID != "" {
				q.Set("collection_id", opts.CollectionID)
			}
			if opts.IncludeAllRoles {
				q.Add("include[]", "all_roles")
			}
		}
		if marker != "" {
			q.Set("marker", marker)
		}
		var result ResultEnvelope[Role]
		if err := c.do(ctx, http.MethodGet, "/api/roles", q, nil, &result); err != nil {
			return nil, err
		}
		return &result, nil
	})
}

// GetRole returns a single role assignment by ID.
func (c *Client) GetRole(ctx context.Context, roleID string) (*Role, error) {
	var result ResultEnvelope[Role]
	if err := c.do(ctx, http.MethodGet, "/api/roles/"+roleID, nil, nil, &result); err != nil {
		return nil, err
	}
	return first(&result)
}

// CreateRole creates a new role assignment.
// Use [PrincipalIdentity] or [PrincipalGroup] to build the principal URN.
func (c *Client) CreateRole(ctx context.Context, role *RoleCreate) (*Role, error) {
	if role.DataType == "" {
		role.DataType = "role#1.0.0"
	}
	var result ResultEnvelope[Role]
	if err := c.do(ctx, http.MethodPost, "/api/roles", nil, role, &result); err != nil {
		return nil, err
	}
	return first(&result)
}

// DeleteRole removes a role assignment.
func (c *Client) DeleteRole(ctx context.Context, roleID string) error {
	return c.do(ctx, http.MethodDelete, "/api/roles/"+roleID, nil, nil, nil)
}
