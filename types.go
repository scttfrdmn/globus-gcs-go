package gcs

import (
	"encoding/json"
	"fmt"
	"time"
)

// ResultEnvelope is the standard response wrapper for all GCS Manager API responses.
// T is the type of items in the Data array.
type ResultEnvelope[T any] struct {
	DataType            string               `json:"DATA_TYPE"`
	Code                string               `json:"code"`
	Message             string               `json:"message"`
	HTTPResponseCode    int                  `json:"http_response_code"`
	Detail              any                  `json:"detail"`
	Data                []T                  `json:"data"`
	HasNextPage         bool                 `json:"has_next_page"`
	Marker              *string              `json:"marker"`
	AuthorizationParams *AuthorizationParams `json:"authorization_parameters,omitempty"`
}

// AuthorizationParams is included in 401/403 responses to guide re-authentication.
type AuthorizationParams struct {
	SessionMessage string   `json:"session_message,omitempty"`
	RequiredScopes []string `json:"required_scopes,omitempty"`
}

// first returns the first element of the envelope's Data array.
// Most single-resource responses (GET by ID, POST, PATCH, PUT) wrap the result
// in a single-element data array.
func first[T any](r *ResultEnvelope[T]) (*T, error) {
	if len(r.Data) == 0 {
		return nil, &GCSError{
			Code:       "empty_response",
			Message:    "API returned success but data array was empty",
			StatusCode: r.HTTPResponseCode,
		}
	}
	return &r.Data[0], nil
}

// ListOptions controls pagination for list requests.
type ListOptions struct {
	// PageSize sets the number of items per page. 0 uses the server default.
	PageSize int
	// Marker is the pagination cursor from a previous response.
	Marker string
}

// ─── Endpoint ────────────────────────────────────────────────────────────────

// Endpoint represents a GCS endpoint.
type Endpoint struct {
	DataType        string  `json:"DATA_TYPE"`
	ID              string  `json:"id"`
	DisplayName     string  `json:"display_name"`
	Organization    string  `json:"organization,omitempty"`
	Department      string  `json:"department,omitempty"`
	ContactEmail    string  `json:"contact_email,omitempty"`
	ContactInfo     string  `json:"contact_info,omitempty"`
	InfoLink        string  `json:"info_link,omitempty"`
	Description     string  `json:"description,omitempty"`
	Owner           string  `json:"owner"`
	SubscriptionID  string  `json:"subscription_id,omitempty"`
	Public          bool    `json:"public"`
	HighAssurance   bool    `json:"high_assurance"`
	ForceEncryption bool    `json:"force_encryption"`
	DisableVerify   bool    `json:"disable_verify"`
	Keywords        []string `json:"keywords,omitempty"`
}

// EndpointUpdate is used to update endpoint fields with PATCH /api/endpoint.
// Only non-zero/non-nil fields are sent.
type EndpointUpdate struct {
	DataType        string   `json:"DATA_TYPE"`
	DisplayName     string   `json:"display_name,omitempty"`
	Organization    string   `json:"organization,omitempty"`
	Department      string   `json:"department,omitempty"`
	ContactEmail    string   `json:"contact_email,omitempty"`
	ContactInfo     string   `json:"contact_info,omitempty"`
	InfoLink        string   `json:"info_link,omitempty"`
	Description     string   `json:"description,omitempty"`
	Public          *bool    `json:"public,omitempty"`
	HighAssurance   *bool    `json:"high_assurance,omitempty"`
	ForceEncryption *bool    `json:"force_encryption,omitempty"`
	DisableVerify   *bool    `json:"disable_verify,omitempty"`
	Keywords        []string `json:"keywords,omitempty"`
}

// ─── Node ─────────────────────────────────────────────────────────────────────

// Node represents a GCS node.
type Node struct {
	DataType          string   `json:"DATA_TYPE"`
	ID                string   `json:"id"`
	Status            string   `json:"status"` // "active" or a maintenance message
	IPAddresses       []string `json:"ip_addresses"`
	IncomingPortRange []int    `json:"incoming_port_range,omitempty"` // [min, max]
	OutgoingPortRange []int    `json:"outgoing_port_range,omitempty"` // [min, max]
}

// NodeCreate is used to create a new node with POST /api/nodes.
type NodeCreate struct {
	DataType          string   `json:"DATA_TYPE"`
	IPAddresses       []string `json:"ip_addresses"`
	IncomingPortRange []int    `json:"incoming_port_range,omitempty"`
	OutgoingPortRange []int    `json:"outgoing_port_range,omitempty"`
}

// NodeUpdate is used to update node fields with PATCH /api/nodes/{id}.
type NodeUpdate struct {
	DataType          string   `json:"DATA_TYPE"`
	Status            string   `json:"status,omitempty"`
	IPAddresses       []string `json:"ip_addresses,omitempty"`
	IncomingPortRange []int    `json:"incoming_port_range,omitempty"`
	OutgoingPortRange []int    `json:"outgoing_port_range,omitempty"`
}

// ─── StorageGateway ───────────────────────────────────────────────────────────

// StorageGateway represents a GCS storage gateway.
type StorageGateway struct {
	DataType                string                 `json:"DATA_TYPE"`
	ID                      string                 `json:"id"`
	DisplayName             string                 `json:"display_name"`
	ConnectorID             string                 `json:"connector_id"`
	HighAssurance           bool                   `json:"high_assurance"`
	RequireMFA              bool                   `json:"require_mfa"`
	AdminManagedCredentials bool                   `json:"admin_managed_credentials"`
	AllowedDomains          []string               `json:"allowed_domains,omitempty"`
	IdentityMappings        []IdentityMapping      `json:"identity_mappings,omitempty"`
	RestrictPaths           *PathRestrictions      `json:"restrict_paths,omitempty"`
	Policies                json.RawMessage        `json:"policies,omitempty"`
}

// StorageGatewayCreate is used to create a storage gateway.
type StorageGatewayCreate struct {
	DataType                string            `json:"DATA_TYPE"`
	DisplayName             string            `json:"display_name"`
	ConnectorID             string            `json:"connector_id"`
	HighAssurance           bool              `json:"high_assurance,omitempty"`
	RequireMFA              bool              `json:"require_mfa,omitempty"`
	AdminManagedCredentials bool              `json:"admin_managed_credentials,omitempty"`
	AllowedDomains          []string          `json:"allowed_domains,omitempty"`
	IdentityMappings        []IdentityMapping `json:"identity_mappings,omitempty"`
	RestrictPaths           *PathRestrictions `json:"restrict_paths,omitempty"`
	Policies                any               `json:"policies,omitempty"`
}

// StorageGatewayUpdate is used to update storage gateway fields with PATCH.
type StorageGatewayUpdate struct {
	DataType                string            `json:"DATA_TYPE"`
	DisplayName             string            `json:"display_name,omitempty"`
	HighAssurance           *bool             `json:"high_assurance,omitempty"`
	RequireMFA              *bool             `json:"require_mfa,omitempty"`
	AdminManagedCredentials *bool             `json:"admin_managed_credentials,omitempty"`
	AllowedDomains          []string          `json:"allowed_domains,omitempty"`
	IdentityMappings        []IdentityMapping `json:"identity_mappings,omitempty"`
	RestrictPaths           *PathRestrictions `json:"restrict_paths,omitempty"`
	Policies                any               `json:"policies,omitempty"`
}

// S3ConnectorID is the well-known Globus connector ID for Amazon S3.
const S3ConnectorID = "7c100eae-40fe-11e9-95a3-9cb6d0d9fd63"

// S3StorageGatewayPolicies holds S3-specific storage gateway configuration.
type S3StorageGatewayPolicies struct {
	DataType   string   `json:"DATA_TYPE"`
	S3Endpoint string   `json:"s3_endpoint"`
	S3Buckets  []string `json:"s3_buckets,omitempty"`
	// S3AllowMultiKeys allows the first path component to be used as a bucket name.
	S3AllowMultiKeys     bool     `json:"s3_allow_multi_keys,omitempty"`
	S3UserCredentialType string   `json:"s3_user_credential_type,omitempty"` // "none"|"static"|"user"
}

// ─── Collection ───────────────────────────────────────────────────────────────

// CollectionType constants.
const (
	CollectionTypeMapped = "mapped"
	CollectionTypeGuest  = "guest"
)

// Collection represents a GCS collection (mapped or guest).
type Collection struct {
	DataType              string     `json:"DATA_TYPE"`
	ID                    string     `json:"id"`
	CollectionType        string     `json:"collection_type"`
	StorageGatewayID      string     `json:"storage_gateway_id,omitempty"`
	UserCredentialID      string     `json:"user_credential_id,omitempty"`
	CollectionBasePath    string     `json:"collection_base_path"`
	DisplayName           string     `json:"display_name"`
	MappedCollectionID    string     `json:"mapped_collection_id,omitempty"`
	Organization          string     `json:"organization,omitempty"`
	Description           string     `json:"description,omitempty"`
	Department            string     `json:"department,omitempty"`
	ContactEmail          string     `json:"contact_email,omitempty"`
	InfoLink              string     `json:"info_link,omitempty"`
	Keywords              []string   `json:"keywords,omitempty"`
	Public                bool       `json:"public"`
	AllowGuestCollections bool       `json:"allow_guest_collections"`
	ForceEncryption       bool       `json:"force_encryption"`
	ForceVerify           bool       `json:"force_verify"`
	DisableVerify         bool       `json:"disable_verify"`
	HighAssurance         bool       `json:"high_assurance"`
	RequireMFA            bool       `json:"require_mfa"`
	EnableHTTPS           bool       `json:"enable_https"`
	DomainName            string     `json:"domain_name,omitempty"`
	DefaultDirectory      string     `json:"default_directory,omitempty"`
	DeleteProtected       bool       `json:"delete_protected"`
	CreatedAt             *time.Time `json:"created_at,omitempty"`
	LastAccess            *time.Time `json:"last_access,omitempty"`
	Deleted               bool       `json:"deleted"`
}

// CollectionCreate is used to create a mapped or guest collection.
type CollectionCreate struct {
	DataType              string   `json:"DATA_TYPE"`
	CollectionType        string   `json:"collection_type"`
	StorageGatewayID      string   `json:"storage_gateway_id,omitempty"`
	UserCredentialID      string   `json:"user_credential_id,omitempty"`
	CollectionBasePath    string   `json:"collection_base_path"`
	DisplayName           string   `json:"display_name"`
	MappedCollectionID    string   `json:"mapped_collection_id,omitempty"`
	Organization          string   `json:"organization,omitempty"`
	Description           string   `json:"description,omitempty"`
	Public                *bool    `json:"public,omitempty"`
	AllowGuestCollections *bool    `json:"allow_guest_collections,omitempty"`
	ForceEncryption       *bool    `json:"force_encryption,omitempty"`
	EnableHTTPS           *bool    `json:"enable_https,omitempty"`
	DefaultDirectory      string   `json:"default_directory,omitempty"`
	Keywords              []string `json:"keywords,omitempty"`
}

// CollectionUpdate is used to update collection fields with PATCH.
type CollectionUpdate struct {
	DataType              string   `json:"DATA_TYPE"`
	DisplayName           string   `json:"display_name,omitempty"`
	Organization          string   `json:"organization,omitempty"`
	Description           string   `json:"description,omitempty"`
	Department            string   `json:"department,omitempty"`
	ContactEmail          string   `json:"contact_email,omitempty"`
	Keywords              []string `json:"keywords,omitempty"`
	Public                *bool    `json:"public,omitempty"`
	AllowGuestCollections *bool    `json:"allow_guest_collections,omitempty"`
	ForceEncryption       *bool    `json:"force_encryption,omitempty"`
	ForceVerify           *bool    `json:"force_verify,omitempty"`
	DisableVerify         *bool    `json:"disable_verify,omitempty"`
	EnableHTTPS           *bool    `json:"enable_https,omitempty"`
	DeleteProtected       *bool    `json:"delete_protected,omitempty"`
	DefaultDirectory      string   `json:"default_directory,omitempty"`
}

// ListCollectionsOptions filters the collection list response.
type ListCollectionsOptions struct {
	ListOptions
	// StorageGatewayID filters to collections on a specific storage gateway.
	StorageGatewayID string
	// MappedCollectionID filters to guest collections on a specific mapped collection.
	MappedCollectionID string
	// CollectionType filters by type: "mapped", "guest", or "" for all.
	CollectionType string
	// IncludePrivatePolicies requests private policy fields in the response.
	IncludePrivatePolicies bool
}

// ─── Role ─────────────────────────────────────────────────────────────────────

// Role constants for the role field.
const (
	RoleOwner          = "owner"
	RoleAdministrator  = "administrator"
	RoleAccessManager  = "access_manager"
	RoleActivityManager = "activity_manager"
	RoleActivityMonitor = "activity_monitor"
	RoleAccessMonitor  = "access_monitor"
)

// Role represents a GCS role assignment.
type Role struct {
	DataType   string `json:"DATA_TYPE"`
	ID         string `json:"id"`
	Principal  string `json:"principal"`            // URN: urn:globus:auth:identity:<uuid> or urn:globus:groups:id:<uuid>
	Collection string `json:"collection,omitempty"` // omitted for endpoint-level roles
	Role       string `json:"role"`
}

// RoleCreate is used to create a role assignment.
type RoleCreate struct {
	DataType   string `json:"DATA_TYPE"`
	Principal  string `json:"principal"`
	Collection string `json:"collection,omitempty"`
	Role       string `json:"role"`
}

// ListRolesOptions filters the roles list.
type ListRolesOptions struct {
	ListOptions
	// CollectionID filters to roles on a specific collection.
	CollectionID string
	// IncludeAllRoles includes roles from parent resources.
	IncludeAllRoles bool
}

// ─── UserCredential ───────────────────────────────────────────────────────────

// UserCredential represents a user's storage gateway credential.
type UserCredential struct {
	DataType         string          `json:"DATA_TYPE"`
	ID               string          `json:"id"`
	ConnectorID      string          `json:"connector_id"`
	StorageGatewayID string          `json:"storage_gateway_id"`
	IdentityID       string          `json:"identity_id"`
	Username         string          `json:"username,omitempty"`
	DisplayName      string          `json:"display_name,omitempty"`
	Policies         json.RawMessage `json:"policies,omitempty"`
	Deleted          bool            `json:"deleted"`
	Invalid          bool            `json:"invalid"`
	Provisioned      bool            `json:"provisioned"`
}

// UserCredentialCreate is used to create a user credential.
type UserCredentialCreate struct {
	DataType         string `json:"DATA_TYPE"`
	StorageGatewayID string `json:"storage_gateway_id"`
	Username         string `json:"username,omitempty"`
	DisplayName      string `json:"display_name,omitempty"`
	Policies         any    `json:"policies,omitempty"`
}

// UserCredentialUpdate is used to update a user credential with PATCH.
type UserCredentialUpdate struct {
	DataType    string `json:"DATA_TYPE"`
	Username    string `json:"username,omitempty"`
	DisplayName string `json:"display_name,omitempty"`
	Policies    any    `json:"policies,omitempty"`
}

// ListUserCredentialsOptions filters the user credentials list.
type ListUserCredentialsOptions struct {
	ListOptions
	// StorageGatewayID filters credentials for a specific gateway.
	StorageGatewayID string
	// IncludeAll requests admin view (all users' credentials).
	IncludeAll bool
}

// ─── SharingPolicy ────────────────────────────────────────────────────────────

// SharingPolicy restricts sharing paths for a mapped collection.
type SharingPolicy struct {
	DataType           string            `json:"DATA_TYPE"`
	ID                 string            `json:"id"`
	CollectionID       string            `json:"collection_id"`
	SharingRestrictPaths *PathRestrictions `json:"sharing_restrict_paths,omitempty"`
	Users              []string          `json:"users"` // null/empty = all users
}

// SharingPolicyCreate is used to create a sharing policy.
type SharingPolicyCreate struct {
	DataType             string            `json:"DATA_TYPE"`
	CollectionID         string            `json:"collection_id"`
	SharingRestrictPaths *PathRestrictions `json:"sharing_restrict_paths,omitempty"`
	Users                []string          `json:"users,omitempty"`
}

// ─── Shared sub-types ────────────────────────────────────────────────────────

// PathRestrictions defines allowed and denied path patterns.
type PathRestrictions struct {
	DataType  string   `json:"DATA_TYPE"`
	None      []string `json:"none,omitempty"`
	Read      []string `json:"read,omitempty"`
	ReadWrite []string `json:"read_write,omitempty"`
}

// IdentityMapping defines how Globus identities map to local user accounts.
type IdentityMapping struct {
	DataType string         `json:"DATA_TYPE"`
	Mappings []IdentityRule `json:"mappings,omitempty"`
}

// IdentityRule is a single mapping rule within an IdentityMapping.
type IdentityRule struct {
	Source string `json:"source"`
	Target string `json:"target"`
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

// PrincipalIdentity returns a Globus identity URN for use in [RoleCreate.Principal].
func PrincipalIdentity(identityID string) string {
	return fmt.Sprintf("urn:globus:auth:identity:%s", identityID)
}

// PrincipalGroup returns a Globus group URN for use in [RoleCreate.Principal].
func PrincipalGroup(groupID string) string {
	return fmt.Sprintf("urn:globus:groups:id:%s", groupID)
}
