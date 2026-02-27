package gcs

import (
	"context"
	"net/http"
	"net/url"
)

// ListSharingPolicies returns all sharing policies on the endpoint.
func (c *Client) ListSharingPolicies(ctx context.Context, opts *ListOptions) ([]SharingPolicy, error) {
	return Collect(ctx, c.NewSharingPolicyPager(opts))
}

// NewSharingPolicyPager returns a [Pager] for iterating over sharing policies.
func (c *Client) NewSharingPolicyPager(opts *ListOptions) *Pager[SharingPolicy] {
	return NewPager(func(ctx context.Context, marker string) (*ResultEnvelope[SharingPolicy], error) {
		q := url.Values{}
		applyListOptions(q, opts)
		if marker != "" {
			q.Set("marker", marker)
		}
		var result ResultEnvelope[SharingPolicy]
		if err := c.do(ctx, http.MethodGet, "/api/sharing_policies", q, nil, &result); err != nil {
			return nil, err
		}
		return &result, nil
	})
}

// GetSharingPolicy returns a single sharing policy by ID.
func (c *Client) GetSharingPolicy(ctx context.Context, policyID string) (*SharingPolicy, error) {
	var result ResultEnvelope[SharingPolicy]
	if err := c.do(ctx, http.MethodGet, "/api/sharing_policies/"+policyID, nil, nil, &result); err != nil {
		return nil, err
	}
	return first(&result)
}

// CreateSharingPolicy creates a sharing policy on a mapped collection.
func (c *Client) CreateSharingPolicy(ctx context.Context, policy *SharingPolicyCreate) (*SharingPolicy, error) {
	if policy.DataType == "" {
		policy.DataType = "sharing_policy#1.0.0"
	}
	var result ResultEnvelope[SharingPolicy]
	if err := c.do(ctx, http.MethodPost, "/api/sharing_policies", nil, policy, &result); err != nil {
		return nil, err
	}
	return first(&result)
}

// DeleteSharingPolicy removes a sharing policy.
func (c *Client) DeleteSharingPolicy(ctx context.Context, policyID string) error {
	return c.do(ctx, http.MethodDelete, "/api/sharing_policies/"+policyID, nil, nil, nil)
}
