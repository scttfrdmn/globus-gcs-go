# globus-gcs-go

A Go client library for the [Globus Connect Server v5 Manager API](https://docs.globus.org/globus-connect-server/v5/api/).

The GCS Manager API provides programmatic management of GCS endpoint configuration,
nodes, storage gateways, collections, roles, and user credentials. It is distinct from
the Globus Transfer and Auth APIs — it runs on each endpoint instance and is not covered
by the Globus Python SDK or `globus-go-sdk`.

## Installation

```bash
go get github.com/scttfrdmn/globus-gcs-go
```

Requires Go 1.21+.

## Quick Start

```go
import "github.com/scttfrdmn/globus-gcs-go"

// Create a client. Base URL is your endpoint's GCS Manager domain.
// Obtain an access token scoped to the endpoint using the Globus Auth API:
//   scope := gcs.ManageCollectionsScope(endpointID)
client, err := gcs.NewClient(
    "https://abc123.54ef.data.globus.org/api/",
    &gcs.StaticAuthorizer{Token: accessToken},
)

// List all nodes
nodes, err := client.ListNodes(ctx)

// List all collections
collections, err := client.ListCollections(ctx, nil)

// Delete a collection
err = client.DeleteCollection(ctx, "collection-uuid")

// Delete the endpoint (irreversible)
err = client.DeleteEndpoint(ctx)
```

## Authentication

All operations require a bearer token scoped to the target endpoint:

```go
scope := gcs.ManageCollectionsScope(endpointID)
// scope = "urn:globus:auth:scope:<endpoint-id>:manage_collections"
```

Obtain a token via client credentials flow using the Globus Auth API, then pass it
as a `StaticAuthorizer`. Any struct that satisfies the `Authorizer` interface works,
including authorizers from `github.com/scttfrdmn/globus-go-sdk`.

For guest collection creation on non-HA endpoints, use:

```go
scope := gcs.ManageCollectionsScopeWithDataAccess(endpointID, mappedCollectionID)
```

## Resources

| Resource | Operations |
|---|---|
| **Endpoint** | Get, Update, Delete |
| **Nodes** | List, Get, Create, Update, Replace, Delete |
| **Storage Gateways** | List, Get, Create, Update, Delete |
| **Collections** | List, Get, Create, Update, Delete, BatchDelete |
| **Roles** | List, Get, Create, Delete |
| **User Credentials** | List, Get, Create, Update, Delete |
| **Sharing Policies** | List, Get, Create, Delete |

## Pagination

List methods collect all pages by default. For manual pagination, use the `NewXxxPager`
methods:

```go
pager := client.NewCollectionPager(nil)
for pager.HasNext() {
    page, err := pager.Next(ctx)
    // process page
}

// Or collect all at once (same as ListCollections):
all, err := gcs.Collect(ctx, client.NewCollectionPager(nil))
```

## Error Handling

```go
err := client.DeleteCollection(ctx, id)
if gcs.IsNotFound(err) {
    // collection already gone
}
if gcs.IsForbidden(err) {
    // token lacks manage_collections scope or required role
}
```

## Relation to elastic-gcs

This library is the direct API layer for [elastic-gcs](https://github.com/scttfrdmn/elastic-gcs),
an auto-scaling GCS deployment on AWS. It replaces SSM-based `globus-connect-server` CLI
invocations with direct REST API calls, eliminating the dependency on the control node
being running for read and teardown operations.

## License

Apache 2.0 — see [LICENSE](LICENSE).
