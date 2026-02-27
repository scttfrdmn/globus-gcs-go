# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-02-26

### Added
- Initial release.
- `Client` with `NewClient(baseURL, authorizer, opts...)` constructor.
- `Authorizer` interface + `StaticAuthorizer` for fixed bearer tokens.
- `ManageCollectionsScope` and `ManageCollectionsScopeWithDataAccess` scope helpers.
- `ResultEnvelope[T]` generic response wrapper; `Pager[T]` for cursor-based pagination.
- `Collect[T]` helper to drain all pages into a slice.
- **Endpoint**: `GetEndpoint`, `UpdateEndpoint`, `DeleteEndpoint`.
- **Nodes**: `ListNodes`, `NewNodePager`, `GetNode`, `CreateNode`, `UpdateNode`, `ReplaceNode`, `DeleteNode`.
- **Storage Gateways**: `ListStorageGateways`, `NewStorageGatewayPager`, `GetStorageGateway`, `CreateStorageGateway`, `UpdateStorageGateway`, `DeleteStorageGateway`.
- **Collections**: `ListCollections`, `NewCollectionPager`, `GetCollection`, `CreateCollection`, `UpdateCollection`, `DeleteCollection`, `BatchDeleteCollections`.
- **Roles**: `ListRoles`, `NewRolePager`, `GetRole`, `CreateRole`, `DeleteRole`.
- **User Credentials**: `ListUserCredentials`, `NewUserCredentialPager`, `GetUserCredential`, `CreateUserCredential`, `UpdateUserCredential`, `DeleteUserCredential`.
- **Sharing Policies**: `ListSharingPolicies`, `NewSharingPolicyPager`, `GetSharingPolicy`, `CreateSharingPolicy`, `DeleteSharingPolicy`.
- `GCSError` type with `IsNotFound`, `IsForbidden`, `IsUnauthorized`, `IsSubscriptionRequired`, `IsConflict` helpers.
- `S3ConnectorID` constant and `S3StorageGatewayPolicies` struct for S3 gateway configuration.
- `PrincipalIdentity` and `PrincipalGroup` helpers for building role principal URNs.

[Unreleased]: https://github.com/scttfrdmn/globus-gcs-go/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/scttfrdmn/globus-gcs-go/releases/tag/v0.1.0
