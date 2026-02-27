package gcs

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Authorizer provides an Authorization header value for HTTP requests.
// Implementations of globus-go-sdk auth.Authorizer satisfy this interface.
type Authorizer interface {
	GetAuthorizationHeader(ctx context.Context) (string, error)
}

// StaticAuthorizer is a simple Authorizer that returns a fixed bearer token.
// Use this when you have already obtained an access token.
type StaticAuthorizer struct {
	Token string
}

// GetAuthorizationHeader implements [Authorizer].
func (a *StaticAuthorizer) GetAuthorizationHeader(_ context.Context) (string, error) {
	return "Bearer " + a.Token, nil
}

// ManageCollectionsScope returns the endpoint-specific scope string required
// for all GCS Manager API operations on the given endpoint.
func ManageCollectionsScope(endpointID string) string {
	return fmt.Sprintf("urn:globus:auth:scope:%s:manage_collections", endpointID)
}

// ManageCollectionsScopeWithDataAccess returns a manage_collections scope with
// a dependent data_access scope for a specific mapped collection. Required when
// creating guest collections on non-high-assurance endpoints.
func ManageCollectionsScopeWithDataAccess(endpointID, mappedCollectionID string) string {
	return fmt.Sprintf(
		"urn:globus:auth:scope:%s:manage_collections[*https://auth.globus.org/scopes/%s/data_access]",
		endpointID, mappedCollectionID,
	)
}

// Option configures a [Client].
type Option func(*clientConfig)

type clientConfig struct {
	httpClient *http.Client
}

// WithHTTPClient sets a custom http.Client for the GCS client.
// Useful for testing or adding custom transports.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *clientConfig) { c.httpClient = hc }
}

// NewClient creates a new GCS Manager API client.
//
// baseURL must be the full endpoint domain base URL, e.g.
// "https://abc123.54ef.data.globus.org/api/". A trailing slash is added if absent.
//
// authorizer provides the Authorization header for every request. Use
// [StaticAuthorizer] for a fixed token or pass an authorizer from the
// Globus Go SDK.
func NewClient(baseURL string, authorizer Authorizer, opts ...Option) (*Client, error) {
	if baseURL == "" {
		return nil, fmt.Errorf("gcs: baseURL is required")
	}
	if authorizer == nil {
		return nil, fmt.Errorf("gcs: authorizer is required")
	}
	if !strings.HasSuffix(baseURL, "/") {
		baseURL += "/"
	}
	// Normalize: ensure the path ends at /api/
	if !strings.Contains(baseURL, "/api/") {
		baseURL = strings.TrimSuffix(baseURL, "/") + "/api/"
	}

	cfg := &clientConfig{
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}
	for _, o := range opts {
		o(cfg)
	}

	return &Client{
		baseURL:    baseURL,
		authorizer: authorizer,
		httpClient: cfg.httpClient,
	}, nil
}
