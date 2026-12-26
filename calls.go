// Code generated from the API description of noglobe. DO NOT EDIT.

package noglobe

import (
	"context"
	"encoding/json"
)

var _ json.RawMessage

// AccessKey is part of an answer or a request of the API.
type AccessKey struct {
	AccessKeyID string `json:"access_key_id"`
	Owner       string `json:"owner"`
	// One of active, inactive
	Status string `json:"status"`
	// Unix seconds
	CreatedAt      int64  `json:"created_at"`
	ExpiresAt      *int64 `json:"expires_at,omitempty"`
	ServiceAccount bool   `json:"service_account"`
	Description    string `json:"description"`
}

// NewAccessKey is part of an answer or a request of the API.
type NewAccessKey struct {
	AccessKeyID string `json:"access_key_id"`
	Owner       string `json:"owner"`
	// One of active, inactive
	Status string `json:"status"`
	// Unix seconds
	CreatedAt      int64  `json:"created_at"`
	ExpiresAt      *int64 `json:"expires_at,omitempty"`
	ServiceAccount bool   `json:"service_account"`
	Description    string `json:"description"`
	// Returned only here
	SecretKey string `json:"secret_key"`
}

// User is part of an answer or a request of the API.
type User struct {
	Name   string `json:"name"`
	IsRoot bool   `json:"is_root"`
	// One of active, disabled
	Status string `json:"status"`
	// Unix seconds
	CreatedAt   int64    `json:"created_at"`
	MFAEnabled  bool     `json:"mfa_enabled"`
	Groups      []string `json:"groups"`
	Policies    []string `json:"policies"`
	Locked      bool     `json:"locked"`
	PasswordSet bool     `json:"password_set"`
}

// UserDetail is part of an answer or a request of the API.
type UserDetail struct {
	Name   string `json:"name"`
	IsRoot bool   `json:"is_root"`
	// One of active, disabled
	Status string `json:"status"`
	// Unix seconds
	CreatedAt   int64    `json:"created_at"`
	MFAEnabled  bool     `json:"mfa_enabled"`
	Groups      []string `json:"groups"`
	Policies    []string `json:"policies"`
	Locked      bool     `json:"locked"`
	PasswordSet bool     `json:"password_set"`
	IsSelf      bool     `json:"is_self"`
	// False if this user has administrative rights that the caller lacks
	CanManage    bool        `json:"can_manage"`
	SessionCount int64       `json:"session_count"`
	AccessKeys   []AccessKey `json:"access_keys"`
}

// Group is part of an answer or a request of the API.
type Group struct {
	Name string `json:"name"`
	// Unix seconds
	CreatedAt int64    `json:"created_at"`
	Members   []string `json:"members"`
	Policies  []string `json:"policies"`
}

// Bucket is part of an answer or a request of the API.
type Bucket struct {
	Name string `json:"name"`
	// Unix seconds
	CreatedAt int64 `json:"created_at"`
	Objects   int64 `json:"objects"`
	Bytes     int64 `json:"bytes"`
	HasPolicy bool  `json:"has_policy"`
	// Readable without an account: everything, or something in it. One of all, some,
	Public *string `json:"public,omitempty"`
}

// Link is part of an answer or a request of the API.
type Link struct {
	ID  string `json:"id"`
	Key string `json:"key"`
	By  string `json:"by"`
	// Unix seconds
	CreatedAt int64 `json:"created_at"`
	// Unix seconds
	ExpiresAt int64 `json:"expires_at"`
	Download  bool  `json:"download"`
	// Path and query of the link, for its creator and root
	Address *string `json:"address,omitempty"`
}

// LifecycleRule is part of an answer or a request of the API.
type LifecycleRule struct {
	ID          string `json:"id"`
	Enabled     bool   `json:"enabled"`
	Prefix      string `json:"prefix"`
	LargerThan  *int64 `json:"larger_than,omitempty"`
	SmallerThan *int64 `json:"smaller_than,omitempty"`
	ExpireDays  *int64 `json:"expire_days,omitempty"`
	// Unix seconds, midnight UTC
	ExpireDate     *int64 `json:"expire_date,omitempty"`
	ExpireMarkers  *bool  `json:"expire_markers,omitempty"`
	NoncurrentDays *int64 `json:"noncurrent_days,omitempty"`
	NoncurrentKeep *int64 `json:"noncurrent_keep,omitempty"`
	AbortDays      *int64 `json:"abort_days,omitempty"`
	// Only objects with all of these tags
	Tags map[string]string `json:"tags,omitempty"`
}

// CorsRule is part of an answer or a request of the API.
type CorsRule struct {
	ID      *string  `json:"id,omitempty"`
	Origins []string `json:"origins"`
	Methods []string `json:"methods"`
	Headers []string `json:"headers,omitempty"`
	Expose  []string `json:"expose,omitempty"`
	// Seconds
	MaxAge *int64 `json:"max_age,omitempty"`
}

// Queue is part of an answer or a request of the API.
type Queue struct {
	// Events that are not sent yet
	Waiting int64 `json:"waiting"`
	// Events dropped because too many were waiting
	Lost int64 `json:"lost"`
	// Why the last attempt failed
	Error *string `json:"error,omitempty"`
	// Unix seconds
	Since *int64 `json:"since,omitempty"`
	// Existing objects are being copied
	Syncing *bool `json:"syncing,omitempty"`
}

// NotificationRule is part of an answer or a request of the API.
type NotificationRule struct {
	ID string `json:"id"`
	// Name of a web hook
	Target string `json:"target"`
	// Such as s3:ObjectCreated:*
	Events []string `json:"events"`
	Prefix *string  `json:"prefix,omitempty"`
	Suffix *string  `json:"suffix,omitempty"`
	Queue  *Queue   `json:"queue,omitempty"`
}

// ReplicationRule is part of an answer or a request of the API.
type ReplicationRule struct {
	ID      string `json:"id"`
	Enabled bool   `json:"enabled"`
	// Name of an S3 server
	Target string `json:"target"`
	// Bucket on that server
	Bucket string  `json:"bucket"`
	Prefix *string `json:"prefix,omitempty"`
	// Also delete there what is deleted here
	Deletes *bool `json:"deletes,omitempty"`
	// Copy the objects that exist already
	Existing *bool  `json:"existing,omitempty"`
	Queue    *Queue `json:"queue,omitempty"`
}

// Target is part of an answer or a request of the API.
type Target struct {
	Name string `json:"name"`
	// One of webhook, s3
	Kind      string `json:"kind"`
	URL       string `json:"url"`
	Region    string `json:"region"`
	AccessKey string `json:"access_key"`
	HasSecret bool   `json:"has_secret"`
	// Certificate authority in PEM format; empty: the public ones
	Ca string `json:"ca"`
	// Buckets that use it
	Buckets []string `json:"buckets"`
}

// DiskCheck is part of an answer or a request of the API.
type DiskCheck struct {
	// Unix seconds; null: requested, not begun
	StartedAt *int64 `json:"started_at,omitempty"`
	// Unix seconds; null: running
	FinishedAt *int64 `json:"finished_at,omitempty"`
	Chunks     int64  `json:"chunks"`
	Bytes      int64  `json:"bytes"`
	// Bad copies that are replaced from good ones
	Replaced int64 `json:"replaced"`
	// Bad copies without a good one
	Lost        int64    `json:"lost"`
	LostObjects []string `json:"lost_objects"`
	// Why the check ended early
	Stopped *string `json:"stopped,omitempty"`
}

// ObjectVersion is part of an answer or a request of the API.
type ObjectVersion struct {
	ID     string  `json:"id"`
	Latest bool    `json:"latest"`
	Marker bool    `json:"marker"`
	Size   *int64  `json:"size,omitempty"`
	ETag   *string `json:"etag,omitempty"`
	// Unix seconds
	Modified  int64                   `json:"modified"`
	LegalHold bool                    `json:"legal_hold"`
	Retention *ObjectVersionRetention `json:"retention,omitempty"`
}

// ObjectVersionRetention is part of an answer or a request of the API.
type ObjectVersionRetention struct {
	// One of GOVERNANCE, COMPLIANCE
	Mode string `json:"mode"`
	// Unix seconds
	Until int64 `json:"until"`
}

// Provider is part of an answer or a request of the API.
type Provider struct {
	ID          *string `json:"id,omitempty"`
	DisplayName string  `json:"display_name"`
	Enabled     bool    `json:"enabled"`
	Issuer      string  `json:"issuer"`
	ClientID    string  `json:"client_id"`
	// Write only; leave out to keep it
	ClientSecret  *string             `json:"client_secret,omitempty"`
	Scopes        []string            `json:"scopes"`
	UsernameClaim string              `json:"username_claim"`
	GroupsClaim   *string             `json:"groups_claim,omitempty"`
	GroupMappings map[string][]string `json:"group_mappings,omitempty"`
	DefaultGroups []string            `json:"default_groups,omitempty"`
	// Create an account at the first sign-in
	CreateUsers bool `json:"create_users"`
	// Only when changing a provider
	RemoveClientSecret *bool `json:"remove_client_secret,omitempty"`
}

// Cluster is part of an answer or a request of the API.
type Cluster struct {
	// One of standalone, distributed
	Mode      string           `json:"mode"`
	Node      int64            `json:"node"`
	Leader    *int64           `json:"leader,omitempty"`
	Voters    ClusterVoters    `json:"voters"`
	Nodes     []ClusterNode    `json:"nodes"`
	Disks     []ClusterDisk    `json:"disks"`
	Repair    ClusterRepair    `json:"repair"`
	Scrub     ClusterScrub     `json:"scrub"`
	Rebalance ClusterRebalance `json:"rebalance"`
}

// ClusterVoters is part of an answer or a request of the API.
type ClusterVoters struct {
	Total  int64 `json:"total"`
	Online int64 `json:"online"`
	Needed int64 `json:"needed"`
}

// ClusterNode is part of an answer or a request of the API.
type ClusterNode struct {
	ID      int64   `json:"id"`
	Address *string `json:"address,omitempty"`
	// One of leader, follower, joining, not a member
	Role   string `json:"role"`
	Online bool   `json:"online"`
	This   bool   `json:"this"`
}

// ClusterDisk is part of an answer or a request of the API.
type ClusterDisk struct {
	ID   string `json:"id"`
	Node *int64 `json:"node,omitempty"`
	// One of online, missing, lost
	Status    string `json:"status"`
	InUse     bool   `json:"in_use"`
	SizeBytes *int64 `json:"size_bytes,omitempty"`
	FreeBytes *int64 `json:"free_bytes,omitempty"`
	// False if too little space is left for new data
	AcceptsData *bool `json:"accepts_data,omitempty"`
}

// ClusterRepair is part of an answer or a request of the API.
type ClusterRepair struct {
	Queued int64 `json:"queued"`
	More   bool  `json:"more"`
}

// ClusterScrub is part of an answer or a request of the API.
type ClusterScrub struct {
	// Every disk is checked so often; 0: never
	Days int64 `json:"days"`
	// By disk id
	Disks map[string]DiskCheck `json:"disks"`
}

// ClusterRebalance is part of an answer or a request of the API.
type ClusterRebalance struct {
	Running    bool   `json:"running"`
	StartedAt  *int64 `json:"started_at,omitempty"`
	FinishedAt *int64 `json:"finished_at,omitempty"`
	Checked    int64  `json:"checked"`
	Moved      int64  `json:"moved"`
	Bytes      int64  `json:"bytes"`
	Failed     int64  `json:"failed"`
	// Why it does not go on at the moment
	Waiting *string `json:"waiting,omitempty"`
}

// ListBucketsResult is part of an answer or a request of the API.
type ListBucketsResult struct {
	Buckets   []Bucket `json:"buckets"`
	CanCreate bool     `json:"can_create"`
}

// GetBucketPolicyResult is part of an answer or a request of the API.
type GetBucketPolicyResult struct {
	Document *string `json:"document,omitempty"`
}

// SetBucketObjectLockDefault is part of an answer or a request of the API.
type SetBucketObjectLockDefault struct {
	// One of GOVERNANCE, COMPLIANCE
	Mode   string `json:"mode"`
	Period int64  `json:"period"`
	Years  bool   `json:"years"`
}

// GetBucketLifecycleResult is part of an answer or a request of the API.
type GetBucketLifecycleResult struct {
	Rules []LifecycleRule `json:"rules"`
}

// GetBucketNotificationsResult is part of an answer or a request of the API.
type GetBucketNotificationsResult struct {
	Rules   []NotificationRule `json:"rules"`
	Targets []string           `json:"targets"`
}

// GetBucketReplicationResult is part of an answer or a request of the API.
type GetBucketReplicationResult struct {
	Rules   []ReplicationRule `json:"rules"`
	Targets []string          `json:"targets"`
}

// ListTargetsResult is part of an answer or a request of the API.
type ListTargetsResult struct {
	Targets []Target `json:"targets"`
}

// TestTargetResult is part of an answer or a request of the API.
type TestTargetResult struct {
	Ok      bool   `json:"ok"`
	Message string `json:"message"`
}

// ListObjectVersionsResult is part of an answer or a request of the API.
type ListObjectVersionsResult struct {
	Versions []ObjectVersion `json:"versions"`
	More     bool            `json:"more"`
}

// ListDeletedObjectsResult is part of an answer or a request of the API.
type ListDeletedObjectsResult struct {
	Entries []ListDeletedObjectsResultEntry `json:"entries"`
	Next    *string                         `json:"next,omitempty"`
}

// ListDeletedObjectsResultEntry is part of an answer or a request of the API.
type ListDeletedObjectsResultEntry struct {
	Key string `json:"key"`
	ID  string `json:"id"`
	// Unix seconds
	DeletedAt int64 `json:"deleted_at"`
}

// GetSharingResult is part of an answer or a request of the API.
type GetSharingResult struct {
	Enabled       bool                     `json:"enabled"`
	Base          *string                  `json:"base,omitempty"`
	Public        []GetSharingResultPublic `json:"public"`
	Links         []Link                   `json:"links"`
	CanPublishAll bool                     `json:"can_publish_all"`
}

// GetSharingResultPublic is part of an answer or a request of the API.
type GetSharingResultPublic struct {
	Path    string `json:"path"`
	Address string `json:"address"`
	By      string `json:"by"`
	// Unix seconds
	At int64 `json:"at"`
}

// SetPublicAccessResult is part of an answer or a request of the API.
type SetPublicAccessResult struct {
	Address string `json:"address"`
}

// DeleteObjectsResult is part of an answer or a request of the API.
type DeleteObjectsResult struct {
	Deleted int64 `json:"deleted"`
	More    bool  `json:"more"`
}

// ListUsersResult is part of an answer or a request of the API.
type ListUsersResult struct {
	Users []User `json:"users"`
}

// ListUserAccessKeysResult is part of an answer or a request of the API.
type ListUserAccessKeysResult struct {
	AccessKeys []AccessKey `json:"access_keys"`
}

// ListGroupsResult is part of an answer or a request of the API.
type ListGroupsResult struct {
	Groups []Group `json:"groups"`
}

// ValidatePolicyResult is part of an answer or a request of the API.
type ValidatePolicyResult struct {
	Valid   bool    `json:"valid"`
	Path    *string `json:"path,omitempty"`
	Message *string `json:"message,omitempty"`
}

// SimulatePolicyResult is part of an answer or a request of the API.
type SimulatePolicyResult struct {
	Allowed bool              `json:"allowed"`
	Reason  string            `json:"reason"`
	Matched []json.RawMessage `json:"matched"`
}

// ListAccessKeysResult is part of an answer or a request of the API.
type ListAccessKeysResult struct {
	Keys []AccessKey `json:"keys"`
}

// CreateBucketRequest holds the arguments of [Admin.CreateBucket].
type CreateBucketRequest struct {
	Name       string `json:"name"`
	Versioning *bool  `json:"versioning,omitempty"`
	ObjectLock *bool  `json:"object_lock,omitempty"`
	Encryption *bool  `json:"encryption,omitempty"`
}

// SetBucketPolicyRequest holds the arguments of [Admin.SetBucketPolicy].
type SetBucketPolicyRequest struct {
	// The JSON policy document as a string
	Document string `json:"document"`
}

// SetBucketVersioningRequest holds the arguments of [Admin.SetBucketVersioning].
type SetBucketVersioningRequest struct {
	Enabled bool `json:"enabled"`
}

// SetBucketEncryptionRequest holds the arguments of [Admin.SetBucketEncryption].
type SetBucketEncryptionRequest struct {
	Enabled bool `json:"enabled"`
}

// SetBucketObjectLockRequest holds the arguments of [Admin.SetBucketObjectLock].
type SetBucketObjectLockRequest struct {
	Default *SetBucketObjectLockDefault `json:"default"`
}

// SetBucketLifecycleRequest holds the arguments of [Admin.SetBucketLifecycle].
type SetBucketLifecycleRequest struct {
	Rules []LifecycleRule `json:"rules"`
}

// SetBucketTagsRequest holds the arguments of [Admin.SetBucketTags].
type SetBucketTagsRequest struct {
	Tags map[string]string `json:"tags"`
}

// SetBucketCorsRequest holds the arguments of [Admin.SetBucketCors].
type SetBucketCorsRequest struct {
	Rules []CorsRule `json:"rules"`
}

// SetBucketNotificationsRequest holds the arguments of [Admin.SetBucketNotifications].
type SetBucketNotificationsRequest struct {
	Rules []NotificationRule `json:"rules"`
}

// SetBucketReplicationRequest holds the arguments of [Admin.SetBucketReplication].
type SetBucketReplicationRequest struct {
	Rules []ReplicationRule `json:"rules"`
}

// SyncBucketReplicationRequest holds the arguments of [Admin.SyncBucketReplication].
type SyncBucketReplicationRequest struct {
	// Id of the rule
	ID string `json:"id"`
}

// CreateTargetRequest holds the arguments of [Admin.CreateTarget].
type CreateTargetRequest struct {
	Name      string  `json:"name"`
	Kind      string  `json:"kind"`
	URL       string  `json:"url"`
	Region    *string `json:"region,omitempty"`
	AccessKey *string `json:"access_key,omitempty"`
	// Secret key, or what web hook calls are signed with. Write only; leave out to keep it
	Secret *string `json:"secret,omitempty"`
	Ca     *string `json:"ca,omitempty"`
}

// UpdateTargetRequest holds the arguments of [Admin.UpdateTarget].
type UpdateTargetRequest struct {
	Kind      string  `json:"kind"`
	URL       string  `json:"url"`
	Region    *string `json:"region,omitempty"`
	AccessKey *string `json:"access_key,omitempty"`
	// Secret key, or what web hook calls are signed with. Write only; leave out to keep it
	Secret *string `json:"secret,omitempty"`
	Ca     *string `json:"ca,omitempty"`
}

// SetObjectTagsRequest holds the arguments of [Admin.SetObjectTags].
type SetObjectTagsRequest struct {
	Key  string            `json:"-"`
	Tags map[string]string `json:"tags"`
}

// ListObjectVersionsRequest holds the arguments of [Admin.ListObjectVersions].
type ListObjectVersionsRequest struct {
	Key string `json:"-"`
}

// ChangeObjectVersionRequest holds the arguments of [Admin.ChangeObjectVersion].
type ChangeObjectVersionRequest struct {
	Key    string `json:"key"`
	ID     string `json:"id"`
	Action string `json:"action"`
}

// ListDeletedObjectsRequest holds the arguments of [Admin.ListDeletedObjects].
type ListDeletedObjectsRequest struct {
	Prefix *string `json:"-"`
	After  *string `json:"-"`
}

// RestoreDeletedObjectRequest holds the arguments of [Admin.RestoreDeletedObject].
type RestoreDeletedObjectRequest struct {
	Key string `json:"key"`
	// Id of the delete marker
	ID string `json:"id"`
}

// GetSharingRequest holds the arguments of [Admin.GetSharing].
type GetSharingRequest struct {
	Key *string `json:"-"`
}

// SetPublicAccessRequest holds the arguments of [Admin.SetPublicAccess].
type SetPublicAccessRequest struct {
	// Object key, folder with a / at the end, or empty for the bucket
	Path   string `json:"path"`
	Public bool   `json:"public"`
}

// CreateShareLinkRequest holds the arguments of [Admin.CreateShareLink].
type CreateShareLinkRequest struct {
	Key      string `json:"key"`
	Seconds  int64  `json:"seconds"`
	Download bool   `json:"download"`
}

// DeleteShareLinkRequest holds the arguments of [Admin.DeleteShareLink].
type DeleteShareLinkRequest struct {
	ID string `json:"-"`
}

// DeleteObjectsRequest holds the arguments of [Admin.DeleteObjects].
type DeleteObjectsRequest struct {
	Keys []string `json:"keys,omitempty"`
	// Folder, ending in /
	Prefix *string `json:"prefix,omitempty"`
}

// AbortUploadRequest holds the arguments of [Admin.AbortUpload].
type AbortUploadRequest struct {
	Key string `json:"-"`
	ID  string `json:"-"`
}

// CreateUserRequest holds the arguments of [Admin.CreateUser].
type CreateUserRequest struct {
	Name     string   `json:"name"`
	Password *string  `json:"password,omitempty"`
	Policies []string `json:"policies,omitempty"`
	Groups   []string `json:"groups,omitempty"`
}

// SetUserStatusRequest holds the arguments of [Admin.SetUserStatus].
type SetUserStatusRequest struct {
	Status string `json:"status"`
}

// SetUserPasswordRequest holds the arguments of [Admin.SetUserPassword].
type SetUserPasswordRequest struct {
	Password string `json:"password"`
}

// AttachUserPolicyRequest holds the arguments of [Admin.AttachUserPolicy].
type AttachUserPolicyRequest struct {
	Policy string `json:"policy"`
}

// CreateAccessKeyRequest holds the arguments of [Admin.CreateAccessKey].
type CreateAccessKeyRequest struct {
	Description   *string `json:"description,omitempty"`
	ExpiresInDays *int64  `json:"expires_in_days,omitempty"`
	Policy        *string `json:"policy,omitempty"`
}

// SetAccessKeyStatusRequest holds the arguments of [Admin.SetAccessKeyStatus].
type SetAccessKeyStatusRequest struct {
	Status string `json:"status"`
}

// CreateGroupRequest holds the arguments of [Admin.CreateGroup].
type CreateGroupRequest struct {
	Name string `json:"name"`
}

// AddGroupMemberRequest holds the arguments of [Admin.AddGroupMember].
type AddGroupMemberRequest struct {
	User string `json:"user"`
}

// AttachGroupPolicyRequest holds the arguments of [Admin.AttachGroupPolicy].
type AttachGroupPolicyRequest struct {
	Policy string `json:"policy"`
}

// SetPolicyRequest holds the arguments of [Admin.SetPolicy].
type SetPolicyRequest struct {
	Name string `json:"name"`
	// The JSON policy document as a string
	Document string `json:"document"`
}

// ValidatePolicyRequest holds the arguments of [Admin.ValidatePolicy].
type ValidatePolicyRequest struct {
	// The JSON policy document as a string
	Document string `json:"document"`
}

// SimulatePolicyRequest holds the arguments of [Admin.SimulatePolicy].
type SimulatePolicyRequest struct {
	User     string              `json:"user"`
	Action   string              `json:"action"`
	Resource string              `json:"resource"`
	Context  map[string][]string `json:"context,omitempty"`
}

// CreateIdentityProviderRequest holds the arguments of [Admin.CreateIdentityProvider].
type CreateIdentityProviderRequest struct {
	DisplayName   string   `json:"display_name"`
	Enabled       bool     `json:"enabled"`
	Issuer        string   `json:"issuer"`
	ClientID      string   `json:"client_id"`
	Scopes        []string `json:"scopes"`
	UsernameClaim string   `json:"username_claim"`
	// Create an account at the first sign-in
	CreateUsers bool    `json:"create_users"`
	ID          *string `json:"id,omitempty"`
	// Write only; leave out to keep it
	ClientSecret  *string             `json:"client_secret,omitempty"`
	GroupsClaim   *string             `json:"groups_claim,omitempty"`
	GroupMappings map[string][]string `json:"group_mappings,omitempty"`
	DefaultGroups []string            `json:"default_groups,omitempty"`
	// Only when changing a provider
	RemoveClientSecret *bool `json:"remove_client_secret,omitempty"`
}

// UpdateIdentityProviderRequest holds the arguments of [Admin.UpdateIdentityProvider].
type UpdateIdentityProviderRequest struct {
	DisplayName   string   `json:"display_name"`
	Enabled       bool     `json:"enabled"`
	Issuer        string   `json:"issuer"`
	ClientID      string   `json:"client_id"`
	Scopes        []string `json:"scopes"`
	UsernameClaim string   `json:"username_claim"`
	// Create an account at the first sign-in
	CreateUsers bool    `json:"create_users"`
	ID          *string `json:"id,omitempty"`
	// Write only; leave out to keep it
	ClientSecret  *string             `json:"client_secret,omitempty"`
	GroupsClaim   *string             `json:"groups_claim,omitempty"`
	GroupMappings map[string][]string `json:"group_mappings,omitempty"`
	DefaultGroups []string            `json:"default_groups,omitempty"`
	// Only when changing a provider
	RemoveClientSecret *bool `json:"remove_client_secret,omitempty"`
}

// TestIdentityProviderRequest holds the arguments of [Admin.TestIdentityProvider].
type TestIdentityProviderRequest struct {
	Issuer string `json:"issuer"`
}

// DeclareDiskLostRequest holds the arguments of [Admin.DeclareDiskLost].
type DeclareDiskLostRequest struct {
	DiskID string `json:"disk_id"`
}

// SetRebalancingRequest holds the arguments of [Admin.SetRebalancing].
type SetRebalancingRequest struct {
	Running bool `json:"running"`
}

// ListBuckets: List buckets.
func (a *Admin) ListBuckets(ctx context.Context) (*ListBucketsResult, error) {
	out := new(ListBucketsResult)
	return out, a.Do(ctx, "GET", "/buckets", nil, nil, out)
}

// CreateBucket: Create a bucket.
func (a *Admin) CreateBucket(ctx context.Context, req CreateBucketRequest) error {
	return a.Do(ctx, "POST", "/buckets", nil, req, nil)
}

// GetBucket: Details of a bucket.
func (a *Admin) GetBucket(ctx context.Context, bucket string) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, a.Do(ctx, "GET", path("/buckets/%s", bucket), nil, nil, out)
}

// DeleteBucket: Delete an empty bucket.
func (a *Admin) DeleteBucket(ctx context.Context, bucket string) error {
	return a.Do(ctx, "DELETE", path("/buckets/%s", bucket), nil, nil, nil)
}

// GetBucketPolicy: Read the bucket policy.
func (a *Admin) GetBucketPolicy(ctx context.Context, bucket string) (*GetBucketPolicyResult, error) {
	out := new(GetBucketPolicyResult)
	return out, a.Do(ctx, "GET", path("/buckets/%s/policy", bucket), nil, nil, out)
}

// SetBucketPolicy: Replace the bucket policy.
func (a *Admin) SetBucketPolicy(ctx context.Context, bucket string, req SetBucketPolicyRequest) error {
	return a.Do(ctx, "PUT", path("/buckets/%s/policy", bucket), nil, req, nil)
}

// DeleteBucketPolicy: Remove the bucket policy.
func (a *Admin) DeleteBucketPolicy(ctx context.Context, bucket string) error {
	return a.Do(ctx, "DELETE", path("/buckets/%s/policy", bucket), nil, nil, nil)
}

// SetBucketVersioning: Turn versioning on or suspend it.
func (a *Admin) SetBucketVersioning(ctx context.Context, bucket string, req SetBucketVersioningRequest) error {
	return a.Do(ctx, "PUT", path("/buckets/%s/versioning", bucket), nil, req, nil)
}

// SetBucketEncryption: Encrypt new objects on disk.
func (a *Admin) SetBucketEncryption(ctx context.Context, bucket string, req SetBucketEncryptionRequest) error {
	return a.Do(ctx, "PUT", path("/buckets/%s/encryption", bucket), nil, req, nil)
}

// SetBucketObjectLock: Turn object lock on, or change the default retention.
func (a *Admin) SetBucketObjectLock(ctx context.Context, bucket string, req SetBucketObjectLockRequest) error {
	return a.Do(ctx, "PUT", path("/buckets/%s/object-lock", bucket), nil, req, nil)
}

// GetBucketLifecycle: Read the lifecycle rules.
func (a *Admin) GetBucketLifecycle(ctx context.Context, bucket string) (*GetBucketLifecycleResult, error) {
	out := new(GetBucketLifecycleResult)
	return out, a.Do(ctx, "GET", path("/buckets/%s/lifecycle", bucket), nil, nil, out)
}

// SetBucketLifecycle: Replace the lifecycle rules; an empty list removes them.
func (a *Admin) SetBucketLifecycle(ctx context.Context, bucket string, req SetBucketLifecycleRequest) error {
	return a.Do(ctx, "PUT", path("/buckets/%s/lifecycle", bucket), nil, req, nil)
}

// SetBucketTags: Replace the tags of a bucket.
func (a *Admin) SetBucketTags(ctx context.Context, bucket string, req SetBucketTagsRequest) error {
	return a.Do(ctx, "PUT", path("/buckets/%s/tags", bucket), nil, req, nil)
}

// SetBucketCors: Replace the rules for web pages of other origins; an empty list removes them.
func (a *Admin) SetBucketCors(ctx context.Context, bucket string, req SetBucketCorsRequest) error {
	return a.Do(ctx, "PUT", path("/buckets/%s/cors", bucket), nil, req, nil)
}

// GetBucketNotifications: Read the notification rules and what waits to be sent.
func (a *Admin) GetBucketNotifications(ctx context.Context, bucket string) (*GetBucketNotificationsResult, error) {
	out := new(GetBucketNotificationsResult)
	return out, a.Do(ctx, "GET", path("/buckets/%s/notifications", bucket), nil, nil, out)
}

// SetBucketNotifications: Replace the notification rules; the field queue is ignored.
func (a *Admin) SetBucketNotifications(ctx context.Context, bucket string, req SetBucketNotificationsRequest) error {
	return a.Do(ctx, "PUT", path("/buckets/%s/notifications", bucket), nil, req, nil)
}

// GetBucketReplication: Read the replication rules and what waits to be sent.
func (a *Admin) GetBucketReplication(ctx context.Context, bucket string) (*GetBucketReplicationResult, error) {
	out := new(GetBucketReplicationResult)
	return out, a.Do(ctx, "GET", path("/buckets/%s/replication", bucket), nil, nil, out)
}

// SetBucketReplication: Replace the replication rules; the field queue is ignored.
func (a *Admin) SetBucketReplication(ctx context.Context, bucket string, req SetBucketReplicationRequest) error {
	return a.Do(ctx, "PUT", path("/buckets/%s/replication", bucket), nil, req, nil)
}

// SyncBucketReplication: Copy all objects again that the other side does not have.
func (a *Admin) SyncBucketReplication(ctx context.Context, bucket string, req SyncBucketReplicationRequest) error {
	return a.Do(ctx, "POST", path("/buckets/%s/replication/sync", bucket), nil, req, nil)
}

// ListTargets: List web hooks and S3 servers.
func (a *Admin) ListTargets(ctx context.Context) (*ListTargetsResult, error) {
	out := new(ListTargetsResult)
	return out, a.Do(ctx, "GET", "/admin/targets", nil, nil, out)
}

// CreateTarget: Add a web hook or an S3 server.
func (a *Admin) CreateTarget(ctx context.Context, req CreateTargetRequest) error {
	return a.Do(ctx, "POST", "/admin/targets", nil, req, nil)
}

// UpdateTarget: Change a target.
func (a *Admin) UpdateTarget(ctx context.Context, target string, req UpdateTargetRequest) error {
	return a.Do(ctx, "PUT", path("/admin/targets/%s", target), nil, req, nil)
}

// DeleteTarget: Remove a target that no bucket uses.
func (a *Admin) DeleteTarget(ctx context.Context, target string) error {
	return a.Do(ctx, "DELETE", path("/admin/targets/%s", target), nil, nil, nil)
}

// TestTarget: Try to reach a target with its credentials.
func (a *Admin) TestTarget(ctx context.Context, target string) (*TestTargetResult, error) {
	out := new(TestTargetResult)
	return out, a.Do(ctx, "POST", path("/admin/targets/%s/test", target), nil, nil, out)
}

// SetObjectTags: Replace the tags of an object.
func (a *Admin) SetObjectTags(ctx context.Context, bucket string, req SetObjectTagsRequest) error {
	q := query{}
	q.set("key", req.Key)
	return a.Do(ctx, "PUT", path("/buckets/%s/object/tags", bucket), q, req, nil)
}

// ListObjectVersions: Versions of one object, newest first.
func (a *Admin) ListObjectVersions(ctx context.Context, bucket string, req ListObjectVersionsRequest) (*ListObjectVersionsResult, error) {
	q := query{}
	q.set("key", req.Key)
	out := new(ListObjectVersionsResult)
	return out, a.Do(ctx, "GET", path("/buckets/%s/versions", bucket), q, nil, out)
}

// ChangeObjectVersion: Make a version the current one, or delete it for good.
func (a *Admin) ChangeObjectVersion(ctx context.Context, bucket string, req ChangeObjectVersionRequest) error {
	return a.Do(ctx, "POST", path("/buckets/%s/versions", bucket), nil, req, nil)
}

// ListDeletedObjects: Objects hidden by a delete marker.
func (a *Admin) ListDeletedObjects(ctx context.Context, bucket string, req ListDeletedObjectsRequest) (*ListDeletedObjectsResult, error) {
	q := query{}
	if req.Prefix != nil {
		q.set("prefix", *req.Prefix)
	}
	if req.After != nil {
		q.set("after", *req.After)
	}
	out := new(ListDeletedObjectsResult)
	return out, a.Do(ctx, "GET", path("/buckets/%s/deleted", bucket), q, nil, out)
}

// RestoreDeletedObject: Bring a deleted object back.
func (a *Admin) RestoreDeletedObject(ctx context.Context, bucket string, req RestoreDeletedObjectRequest) error {
	return a.Do(ctx, "POST", path("/buckets/%s/undelete", bucket), nil, req, nil)
}

// GetSharing: What people without an account can read.
func (a *Admin) GetSharing(ctx context.Context, bucket string, req GetSharingRequest) (*GetSharingResult, error) {
	q := query{}
	if req.Key != nil {
		q.set("key", *req.Key)
	}
	out := new(GetSharingResult)
	return out, a.Do(ctx, "GET", path("/buckets/%s/sharing", bucket), q, nil, out)
}

// SetPublicAccess: Make an object, a folder or the bucket public or private.
func (a *Admin) SetPublicAccess(ctx context.Context, bucket string, req SetPublicAccessRequest) (*SetPublicAccessResult, error) {
	out := new(SetPublicAccessResult)
	return out, a.Do(ctx, "PUT", path("/buckets/%s/sharing/public", bucket), nil, req, out)
}

// CreateShareLink: Create a link to an object.
func (a *Admin) CreateShareLink(ctx context.Context, bucket string, req CreateShareLinkRequest) (*Link, error) {
	out := new(Link)
	return out, a.Do(ctx, "POST", path("/buckets/%s/sharing/links", bucket), nil, req, out)
}

// DeleteShareLink: End a link.
func (a *Admin) DeleteShareLink(ctx context.Context, bucket string, req DeleteShareLinkRequest) error {
	q := query{}
	q.set("id", req.ID)
	return a.Do(ctx, "DELETE", path("/buckets/%s/sharing/links", bucket), q, nil, nil)
}

// DeleteObjects: Delete up to 1000 keys, or a folder: repeat it while more is true.
func (a *Admin) DeleteObjects(ctx context.Context, bucket string, req DeleteObjectsRequest) (*DeleteObjectsResult, error) {
	out := new(DeleteObjectsResult)
	return out, a.Do(ctx, "POST", path("/buckets/%s/delete", bucket), nil, req, out)
}

// ListUnfinishedUploads: Unfinished multipart uploads.
func (a *Admin) ListUnfinishedUploads(ctx context.Context, bucket string) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, a.Do(ctx, "GET", path("/buckets/%s/uploads", bucket), nil, nil, out)
}

// AbortUpload: Abort a multipart upload.
func (a *Admin) AbortUpload(ctx context.Context, bucket string, req AbortUploadRequest) error {
	q := query{}
	q.set("key", req.Key)
	q.set("id", req.ID)
	return a.Do(ctx, "DELETE", path("/buckets/%s/uploads", bucket), q, nil, nil)
}

// ListUsers: List users.
func (a *Admin) ListUsers(ctx context.Context) (*ListUsersResult, error) {
	out := new(ListUsersResult)
	return out, a.Do(ctx, "GET", "/iam/users", nil, nil, out)
}

// CreateUser: Create a user.
func (a *Admin) CreateUser(ctx context.Context, req CreateUserRequest) error {
	return a.Do(ctx, "POST", "/iam/users", nil, req, nil)
}

// GetUser: Details of a user.
func (a *Admin) GetUser(ctx context.Context, user string) (*UserDetail, error) {
	out := new(UserDetail)
	return out, a.Do(ctx, "GET", path("/iam/users/%s", user), nil, nil, out)
}

// DeleteUser: Delete a user.
func (a *Admin) DeleteUser(ctx context.Context, user string) error {
	return a.Do(ctx, "DELETE", path("/iam/users/%s", user), nil, nil, nil)
}

// SetUserStatus: Enable or disable a user.
func (a *Admin) SetUserStatus(ctx context.Context, user string, req SetUserStatusRequest) error {
	return a.Do(ctx, "POST", path("/iam/users/%s/status", user), nil, req, nil)
}

// SetUserPassword: Set a user's password.
func (a *Admin) SetUserPassword(ctx context.Context, user string, req SetUserPasswordRequest) error {
	return a.Do(ctx, "POST", path("/iam/users/%s/password", user), nil, req, nil)
}

// ResetUserMFA: Remove a user's second factor.
func (a *Admin) ResetUserMFA(ctx context.Context, user string) error {
	return a.Do(ctx, "POST", path("/iam/users/%s/mfa/reset", user), nil, nil, nil)
}

// AttachUserPolicy: Attach a policy.
func (a *Admin) AttachUserPolicy(ctx context.Context, user string, req AttachUserPolicyRequest) error {
	return a.Do(ctx, "POST", path("/iam/users/%s/policies", user), nil, req, nil)
}

// DetachUserPolicy: Detach a policy.
func (a *Admin) DetachUserPolicy(ctx context.Context, user string, policy string) error {
	return a.Do(ctx, "DELETE", path("/iam/users/%s/policies/%s", user, policy), nil, nil, nil)
}

// ListUserSessions: Open sessions of a user.
func (a *Admin) ListUserSessions(ctx context.Context, user string) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, a.Do(ctx, "GET", path("/iam/users/%s/sessions", user), nil, nil, out)
}

// DeleteSession: End a session.
func (a *Admin) DeleteSession(ctx context.Context, sessionId string) error {
	return a.Do(ctx, "DELETE", path("/iam/sessions/%s", sessionId), nil, nil, nil)
}

// ListUserAccessKeys: List a user's access keys.
func (a *Admin) ListUserAccessKeys(ctx context.Context, user string) (*ListUserAccessKeysResult, error) {
	out := new(ListUserAccessKeysResult)
	return out, a.Do(ctx, "GET", path("/iam/users/%s/keys", user), nil, nil, out)
}

// CreateAccessKey: Create an access key or service account.
func (a *Admin) CreateAccessKey(ctx context.Context, user string, req CreateAccessKeyRequest) (*NewAccessKey, error) {
	out := new(NewAccessKey)
	return out, a.Do(ctx, "POST", path("/iam/users/%s/keys", user), nil, req, out)
}

// SetAccessKeyStatus: Enable or disable a key.
func (a *Admin) SetAccessKeyStatus(ctx context.Context, keyId string, req SetAccessKeyStatusRequest) error {
	return a.Do(ctx, "POST", path("/iam/keys/%s/status", keyId), nil, req, nil)
}

// DeleteAccessKey: Delete a key.
func (a *Admin) DeleteAccessKey(ctx context.Context, keyId string) error {
	return a.Do(ctx, "DELETE", path("/iam/keys/%s", keyId), nil, nil, nil)
}

// ListGroups: List groups.
func (a *Admin) ListGroups(ctx context.Context) (*ListGroupsResult, error) {
	out := new(ListGroupsResult)
	return out, a.Do(ctx, "GET", "/iam/groups", nil, nil, out)
}

// CreateGroup: Create a group.
func (a *Admin) CreateGroup(ctx context.Context, req CreateGroupRequest) error {
	return a.Do(ctx, "POST", "/iam/groups", nil, req, nil)
}

// GetGroup: Details of a group.
func (a *Admin) GetGroup(ctx context.Context, group string) (*Group, error) {
	out := new(Group)
	return out, a.Do(ctx, "GET", path("/iam/groups/%s", group), nil, nil, out)
}

// DeleteGroup: Delete a group.
func (a *Admin) DeleteGroup(ctx context.Context, group string) error {
	return a.Do(ctx, "DELETE", path("/iam/groups/%s", group), nil, nil, nil)
}

// AddGroupMember: Add a member.
func (a *Admin) AddGroupMember(ctx context.Context, group string, req AddGroupMemberRequest) error {
	return a.Do(ctx, "POST", path("/iam/groups/%s/members", group), nil, req, nil)
}

// RemoveGroupMember: Remove a member.
func (a *Admin) RemoveGroupMember(ctx context.Context, group string, user string) error {
	return a.Do(ctx, "DELETE", path("/iam/groups/%s/members/%s", group, user), nil, nil, nil)
}

// AttachGroupPolicy: Attach a policy.
func (a *Admin) AttachGroupPolicy(ctx context.Context, group string, req AttachGroupPolicyRequest) error {
	return a.Do(ctx, "POST", path("/iam/groups/%s/policies", group), nil, req, nil)
}

// DetachGroupPolicy: Detach a policy.
func (a *Admin) DetachGroupPolicy(ctx context.Context, group string, policy string) error {
	return a.Do(ctx, "DELETE", path("/iam/groups/%s/policies/%s", group, policy), nil, nil, nil)
}

// ListPolicies: List policies.
func (a *Admin) ListPolicies(ctx context.Context) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, a.Do(ctx, "GET", "/iam/policies", nil, nil, out)
}

// SetPolicy: Create or change a policy.
func (a *Admin) SetPolicy(ctx context.Context, req SetPolicyRequest) error {
	return a.Do(ctx, "POST", "/iam/policies", nil, req, nil)
}

// GetPolicy: A policy with its versions.
func (a *Admin) GetPolicy(ctx context.Context, policy string) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, a.Do(ctx, "GET", path("/iam/policies/%s", policy), nil, nil, out)
}

// DeletePolicy: Delete a policy.
func (a *Admin) DeletePolicy(ctx context.Context, policy string) error {
	return a.Do(ctx, "DELETE", path("/iam/policies/%s", policy), nil, nil, nil)
}

// ValidatePolicy: Check a document without saving.
func (a *Admin) ValidatePolicy(ctx context.Context, req ValidatePolicyRequest) (*ValidatePolicyResult, error) {
	out := new(ValidatePolicyResult)
	return out, a.Do(ctx, "POST", "/iam/policy-check", nil, req, out)
}

// GetPolicyCatalogue: Known actions, conditions and operators.
func (a *Admin) GetPolicyCatalogue(ctx context.Context) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, a.Do(ctx, "GET", "/iam/policy-catalogue", nil, nil, out)
}

// SimulatePolicy: Would this request be allowed?.
func (a *Admin) SimulatePolicy(ctx context.Context, req SimulatePolicyRequest) (*SimulatePolicyResult, error) {
	out := new(SimulatePolicyResult)
	return out, a.Do(ctx, "POST", "/iam/simulate", nil, req, out)
}

// ListIdentityProviders: List providers.
func (a *Admin) ListIdentityProviders(ctx context.Context) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, a.Do(ctx, "GET", "/iam/identity-providers", nil, nil, out)
}

// CreateIdentityProvider: Add a provider.
func (a *Admin) CreateIdentityProvider(ctx context.Context, req CreateIdentityProviderRequest) error {
	return a.Do(ctx, "POST", "/iam/identity-providers", nil, req, nil)
}

// GetIdentityProvider: A provider.
func (a *Admin) GetIdentityProvider(ctx context.Context, provider string) (*Provider, error) {
	out := new(Provider)
	return out, a.Do(ctx, "GET", path("/iam/identity-providers/%s", provider), nil, nil, out)
}

// UpdateIdentityProvider: Change a provider.
func (a *Admin) UpdateIdentityProvider(ctx context.Context, provider string, req UpdateIdentityProviderRequest) error {
	return a.Do(ctx, "PUT", path("/iam/identity-providers/%s", provider), nil, req, nil)
}

// DeleteIdentityProvider: Remove a provider.
func (a *Admin) DeleteIdentityProvider(ctx context.Context, provider string) error {
	return a.Do(ctx, "DELETE", path("/iam/identity-providers/%s", provider), nil, nil, nil)
}

// TestIdentityProvider: Read a provider's configuration.
func (a *Admin) TestIdentityProvider(ctx context.Context, req TestIdentityProviderRequest) error {
	return a.Do(ctx, "POST", "/iam/identity-provider-test", nil, req, nil)
}

// GetSecurityOverview: Findings for the security center.
func (a *Admin) GetSecurityOverview(ctx context.Context) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, a.Do(ctx, "GET", "/security/overview", nil, nil, out)
}

// ListAccessKeys: Every access key.
func (a *Admin) ListAccessKeys(ctx context.Context) (*ListAccessKeysResult, error) {
	out := new(ListAccessKeysResult)
	return out, a.Do(ctx, "GET", "/security/keys", nil, nil, out)
}

// ListSessions: Every open session.
func (a *Admin) ListSessions(ctx context.Context) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, a.Do(ctx, "GET", "/security/sessions", nil, nil, out)
}

// GetSystemInfo: Version and disks of this node.
func (a *Admin) GetSystemInfo(ctx context.Context) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, a.Do(ctx, "GET", "/system/info", nil, nil, out)
}

// GetCluster: Nodes, disks and repairs.
func (a *Admin) GetCluster(ctx context.Context) (*Cluster, error) {
	out := new(Cluster)
	return out, a.Do(ctx, "GET", "/cluster", nil, nil, out)
}

// DeclareDiskLost: Declare a missing disk lost.
func (a *Admin) DeclareDiskLost(ctx context.Context, req DeclareDiskLostRequest) error {
	return a.Do(ctx, "POST", "/cluster/lost-disks", nil, req, nil)
}

// RemoveNode: Remove a stopped node.
func (a *Admin) RemoveNode(ctx context.Context, node string) error {
	return a.Do(ctx, "DELETE", path("/cluster/nodes/%s", node), nil, nil, nil)
}

// StartDiskCheck: Check all stored data now.
func (a *Admin) StartDiskCheck(ctx context.Context) error {
	return a.Do(ctx, "POST", "/cluster/scrub", nil, nil, nil)
}

// SetRebalancing: Start or stop moving data to disks and nodes that were added.
func (a *Admin) SetRebalancing(ctx context.Context, req SetRebalancingRequest) error {
	return a.Do(ctx, "POST", "/cluster/rebalance", nil, req, nil)
}
