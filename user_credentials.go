package gcs

import (
	"context"
	"net/http"
	"net/url"
)

// ListUserCredentials returns all user credentials on the endpoint.
func (c *Client) ListUserCredentials(ctx context.Context, opts *ListUserCredentialsOptions) ([]UserCredential, error) {
	return Collect(ctx, c.NewUserCredentialPager(opts))
}

// NewUserCredentialPager returns a [Pager] for iterating over user credentials.
func (c *Client) NewUserCredentialPager(opts *ListUserCredentialsOptions) *Pager[UserCredential] {
	return NewPager(func(ctx context.Context, marker string) (*ResultEnvelope[UserCredential], error) {
		q := url.Values{}
		if opts != nil {
			applyListOptions(q, &opts.ListOptions)
			if opts.StorageGatewayID != "" {
				q.Set("storage_gateway", opts.StorageGatewayID)
			}
			if opts.IncludeAll {
				q.Add("include[]", "all")
			}
		}
		if marker != "" {
			q.Set("marker", marker)
		}
		var result ResultEnvelope[UserCredential]
		if err := c.do(ctx, http.MethodGet, "/api/user_credentials", q, nil, &result); err != nil {
			return nil, err
		}
		return &result, nil
	})
}

// GetUserCredential returns a single user credential by ID.
func (c *Client) GetUserCredential(ctx context.Context, credentialID string) (*UserCredential, error) {
	var result ResultEnvelope[UserCredential]
	if err := c.do(ctx, http.MethodGet, "/api/user_credentials/"+credentialID, nil, nil, &result); err != nil {
		return nil, err
	}
	return first(&result)
}

// CreateUserCredential creates a new user credential for a storage gateway.
func (c *Client) CreateUserCredential(ctx context.Context, cred *UserCredentialCreate) (*UserCredential, error) {
	if cred.DataType == "" {
		cred.DataType = "user_credential#1.0.0"
	}
	var result ResultEnvelope[UserCredential]
	if err := c.do(ctx, http.MethodPost, "/api/user_credentials", nil, cred, &result); err != nil {
		return nil, err
	}
	return first(&result)
}

// UpdateUserCredential partially updates a user credential via PATCH.
func (c *Client) UpdateUserCredential(ctx context.Context, credentialID string, update *UserCredentialUpdate) (*UserCredential, error) {
	if update.DataType == "" {
		update.DataType = "user_credential#1.0.0"
	}
	var result ResultEnvelope[UserCredential]
	if err := c.do(ctx, http.MethodPatch, "/api/user_credentials/"+credentialID, nil, update, &result); err != nil {
		return nil, err
	}
	return first(&result)
}

// DeleteUserCredential removes a user credential.
func (c *Client) DeleteUserCredential(ctx context.Context, credentialID string) error {
	return c.do(ctx, http.MethodDelete, "/api/user_credentials/"+credentialID, nil, nil, nil)
}
