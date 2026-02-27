// Package gcs provides a Go client for the Globus Connect Server v5 Manager API.
//
// The GCS Manager API is a per-endpoint REST API that provides programmatic
// access to GCS endpoint configuration, nodes, storage gateways, collections,
// roles, and user credentials. Unlike the Globus Transfer or Auth APIs, the
// base URL is endpoint-specific (https://{endpoint-domain}/api/).
//
// # Authentication
//
// All requests require a bearer token scoped to the target endpoint. Use
// [ManageCollectionsScope] to build the correct scope string, then obtain a
// token via a client credentials flow or native app flow using the Globus Auth API.
//
//	scope := gcs.ManageCollectionsScope(endpointID)
//
// Pass the token to [NewClient] via a [StaticAuthorizer] or any implementation
// of the [Authorizer] interface:
//
//	client, err := gcs.NewClient(
//	    "https://abc123.54ef.data.globus.org/api/",
//	    &gcs.StaticAuthorizer{Token: accessToken},
//	)
//
// # Usage
//
//	nodes, err := client.ListNodes(ctx)
//	collections, err := client.ListCollections(ctx, nil)
//	err = client.DeleteCollection(ctx, collectionID)
//	err = client.DeleteEndpoint(ctx)
//
// # Pagination
//
// List methods that may return multiple pages accept an optional [ListOptions]
// argument. The convenience ListXxx methods collect all pages automatically.
// For manual pagination, use the NewXxxPager methods with [Pager].
package gcs
