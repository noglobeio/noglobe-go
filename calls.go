// Code generated from the API description of noglobe. DO NOT EDIT.

package noglobe

import (
	"context"
	"encoding/json"
	"io"
)

var _ json.RawMessage

// Session is part of an answer or a request of the API.
type Session struct {
	// One of ok, mfa_required, mfa_enrollment_required
	Status    string `json:"status"`
	User      string `json:"user"`
	CsrfToken string `json:"csrf_token"`
}

// SessionInfo is part of an answer or a request of the API.
type SessionInfo struct {
	User   string `json:"user"`
	IsRoot bool   `json:"is_root"`
	// Actions on users and the deployment, such as iam:CreateUser, that work on at least one resource. Empty until the second factor is done
	Permissions []string `json:"permissions"`
	// One of ok, mfa_required, mfa_enrollment_required
	Status      string `json:"status"`
	MFAEnrolled bool   `json:"mfa_enrolled"`
	HasPassword bool   `json:"has_password"`
	CsrfToken   string `json:"csrf_token"`
	// Unix seconds
	ExpiresAtUnix   int64 `json:"expires_at_unix"`
	IdleTimeoutSecs int64 `json:"idle_timeout_secs"`
}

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

// StartMfaEnrollmentResult is part of an answer or a request of the API.
type StartMfaEnrollmentResult struct {
	Secret          string `json:"secret"`
	OtpauthURI      string `json:"otpauth_uri"`
	EnrollmentToken string `json:"enrollment_token"`
}

// FinishMfaEnrollmentResult is part of an answer or a request of the API.
type FinishMfaEnrollmentResult struct {
	Status        string   `json:"status"`
	RecoveryCodes []string `json:"recovery_codes"`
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

// SetPublicResult is part of an answer or a request of the API.
type SetPublicResult struct {
	Address string `json:"address"`
}

// PutObjectResult is part of an answer or a request of the API.
type PutObjectResult struct {
	ETag string `json:"etag"`
}

// BeginUploadResult is part of an answer or a request of the API.
type BeginUploadResult struct {
	ID string `json:"id"`
}

// UploadPartResult is part of an answer or a request of the API.
type UploadPartResult struct {
	ETag string `json:"etag"`
}

// CompleteUploadPart is part of an answer or a request of the API.
type CompleteUploadPart struct {
	Part int64  `json:"part"`
	ETag string `json:"etag"`
}

// CompleteUploadResult is part of an answer or a request of the API.
type CompleteUploadResult struct {
	ETag string `json:"etag"`
}

// ListUsersResult is part of an answer or a request of the API.
type ListUsersResult struct {
	Users []User `json:"users"`
}

// ListUserKeysResult is part of an answer or a request of the API.
type ListUserKeysResult struct {
	AccessKeys []AccessKey `json:"access_keys"`
}

// ListGroupsResult is part of an answer or a request of the API.
type ListGroupsResult struct {
	Groups []Group `json:"groups"`
}

// CheckPolicyResult is part of an answer or a request of the API.
type CheckPolicyResult struct {
	Valid   bool    `json:"valid"`
	Path    *string `json:"path,omitempty"`
	Message *string `json:"message,omitempty"`
}

// SimulateResult is part of an answer or a request of the API.
type SimulateResult struct {
	Allowed bool              `json:"allowed"`
	Reason  string            `json:"reason"`
	Matched []json.RawMessage `json:"matched"`
}

// ListAllKeysResult is part of an answer or a request of the API.
type ListAllKeysResult struct {
	Keys []AccessKey `json:"keys"`
}

// StartMfaEnrollmentRequest holds the arguments of [Client.StartMFAEnrollment].
type StartMfaEnrollmentRequest struct {
	CurrentPassword *string `json:"current_password,omitempty"`
}

// FinishMfaEnrollmentRequest holds the arguments of [Client.FinishMFAEnrollment].
type FinishMfaEnrollmentRequest struct {
	EnrollmentToken string `json:"enrollment_token"`
	Code            string `json:"code"`
}

// ChangePasswordRequest holds the arguments of [Client.ChangePassword].
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// CreateBucketRequest holds the arguments of [Client.CreateBucket].
type CreateBucketRequest struct {
	Name       string `json:"name"`
	Versioning *bool  `json:"versioning,omitempty"`
	ObjectLock *bool  `json:"object_lock,omitempty"`
	Encryption *bool  `json:"encryption,omitempty"`
}

// PutBucketPolicyRequest holds the arguments of [Client.PutBucketPolicy].
type PutBucketPolicyRequest struct {
	// The JSON policy document as a string
	Document string `json:"document"`
}

// SetBucketVersioningRequest holds the arguments of [Client.SetBucketVersioning].
type SetBucketVersioningRequest struct {
	Enabled bool `json:"enabled"`
}

// SetBucketEncryptionRequest holds the arguments of [Client.SetBucketEncryption].
type SetBucketEncryptionRequest struct {
	Enabled bool `json:"enabled"`
}

// SetBucketObjectLockRequest holds the arguments of [Client.SetBucketObjectLock].
type SetBucketObjectLockRequest struct {
	Default SetBucketObjectLockDefault `json:"default"`
}

// PutBucketLifecycleRequest holds the arguments of [Client.PutBucketLifecycle].
type PutBucketLifecycleRequest struct {
	Rules []LifecycleRule `json:"rules"`
}

// PutBucketTagsRequest holds the arguments of [Client.PutBucketTags].
type PutBucketTagsRequest struct {
	Tags map[string]string `json:"tags"`
}

// PutBucketCorsRequest holds the arguments of [Client.PutBucketCors].
type PutBucketCorsRequest struct {
	Rules []CorsRule `json:"rules"`
}

// PutBucketNotificationsRequest holds the arguments of [Client.PutBucketNotifications].
type PutBucketNotificationsRequest struct {
	Rules []NotificationRule `json:"rules"`
}

// PutBucketReplicationRequest holds the arguments of [Client.PutBucketReplication].
type PutBucketReplicationRequest struct {
	Rules []ReplicationRule `json:"rules"`
}

// SyncBucketReplicationRequest holds the arguments of [Client.SyncBucketReplication].
type SyncBucketReplicationRequest struct {
	// Id of the rule
	ID string `json:"id"`
}

// CreateTargetRequest holds the arguments of [Client.CreateTarget].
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

// PutTargetRequest holds the arguments of [Client.PutTarget].
type PutTargetRequest struct {
	Kind      string  `json:"kind"`
	URL       string  `json:"url"`
	Region    *string `json:"region,omitempty"`
	AccessKey *string `json:"access_key,omitempty"`
	// Secret key, or what web hook calls are signed with. Write only; leave out to keep it
	Secret *string `json:"secret,omitempty"`
	Ca     *string `json:"ca,omitempty"`
}

// PutObjectTagsRequest holds the arguments of [Client.PutObjectTags].
type PutObjectTagsRequest struct {
	Key  string            `json:"-"`
	Tags map[string]string `json:"tags"`
}

// ListObjectVersionsRequest holds the arguments of [Client.ListObjectVersions].
type ListObjectVersionsRequest struct {
	Key string `json:"-"`
}

// ChangeObjectVersionRequest holds the arguments of [Client.ChangeObjectVersion].
type ChangeObjectVersionRequest struct {
	Key    string `json:"key"`
	ID     string `json:"id"`
	Action string `json:"action"`
}

// ListDeletedObjectsRequest holds the arguments of [Client.ListDeletedObjects].
type ListDeletedObjectsRequest struct {
	Prefix *string `json:"-"`
	After  *string `json:"-"`
}

// UndeleteObjectRequest holds the arguments of [Client.UndeleteObject].
type UndeleteObjectRequest struct {
	Key string `json:"key"`
	// Id of the delete marker
	ID string `json:"id"`
}

// ListObjectsRequest holds the arguments of [Client.ListObjects].
type ListObjectsRequest struct {
	Prefix *string `json:"-"`
	After  *string `json:"-"`
}

// GetSharingRequest holds the arguments of [Client.GetSharing].
type GetSharingRequest struct {
	Key *string `json:"-"`
}

// SetPublicRequest holds the arguments of [Client.SetPublic].
type SetPublicRequest struct {
	// Object key, folder with a / at the end, or empty for the bucket
	Path   string `json:"path"`
	Public bool   `json:"public"`
}

// CreateLinkRequest holds the arguments of [Client.CreateLink].
type CreateLinkRequest struct {
	Key      string `json:"key"`
	Seconds  int64  `json:"seconds"`
	Download bool   `json:"download"`
}

// EndLinkRequest holds the arguments of [Client.EndLink].
type EndLinkRequest struct {
	ID string `json:"-"`
}

// GetObjectDetailsRequest holds the arguments of [Client.GetObjectDetails].
type GetObjectDetailsRequest struct {
	Key string `json:"-"`
}

// PutObjectRequest holds the arguments of [Client.PutObject].
type PutObjectRequest struct {
	Key       string `json:"-"`
	Overwrite *bool  `json:"-"`
}

// GetObjectRequest holds the arguments of [Client.GetObject].
type GetObjectRequest struct {
	Key     string  `json:"-"`
	Version *string `json:"-"`
}

// DeleteObjectsRequest holds the arguments of [Client.DeleteObjects].
type DeleteObjectsRequest struct {
	Keys   []string `json:"keys,omitempty"`
	Prefix *string  `json:"prefix,omitempty"`
}

// BeginUploadRequest holds the arguments of [Client.BeginUpload].
type BeginUploadRequest struct {
	Key         string  `json:"key"`
	ContentType *string `json:"content_type,omitempty"`
	Overwrite   *bool   `json:"overwrite,omitempty"`
}

// AbortUploadRequest holds the arguments of [Client.AbortUpload].
type AbortUploadRequest struct {
	Key string `json:"-"`
	ID  string `json:"-"`
}

// UploadPartRequest holds the arguments of [Client.UploadPart].
type UploadPartRequest struct {
	Key  string `json:"-"`
	ID   string `json:"-"`
	Part int64  `json:"-"`
}

// CompleteUploadRequest holds the arguments of [Client.CompleteUpload].
type CompleteUploadRequest struct {
	Key       string               `json:"key"`
	ID        string               `json:"id"`
	Parts     []CompleteUploadPart `json:"parts"`
	Overwrite *bool                `json:"overwrite,omitempty"`
}

// CreateUserRequest holds the arguments of [Client.CreateUser].
type CreateUserRequest struct {
	Name     string   `json:"name"`
	Password *string  `json:"password,omitempty"`
	Policies []string `json:"policies,omitempty"`
	Groups   []string `json:"groups,omitempty"`
}

// SetUserStatusRequest holds the arguments of [Client.SetUserStatus].
type SetUserStatusRequest struct {
	Status string `json:"status"`
}

// SetUserPasswordRequest holds the arguments of [Client.SetUserPassword].
type SetUserPasswordRequest struct {
	Password string `json:"password"`
}

// AttachUserPolicyRequest holds the arguments of [Client.AttachUserPolicy].
type AttachUserPolicyRequest struct {
	Policy string `json:"policy"`
}

// CreateKeyRequest holds the arguments of [Client.CreateKey].
type CreateKeyRequest struct {
	Description   *string `json:"description,omitempty"`
	ExpiresInDays *int64  `json:"expires_in_days,omitempty"`
	Policy        *string `json:"policy,omitempty"`
}

// SetKeyStatusRequest holds the arguments of [Client.SetKeyStatus].
type SetKeyStatusRequest struct {
	Status string `json:"status"`
}

// CreateGroupRequest holds the arguments of [Client.CreateGroup].
type CreateGroupRequest struct {
	Name string `json:"name"`
}

// AddGroupMemberRequest holds the arguments of [Client.AddGroupMember].
type AddGroupMemberRequest struct {
	User string `json:"user"`
}

// AttachGroupPolicyRequest holds the arguments of [Client.AttachGroupPolicy].
type AttachGroupPolicyRequest struct {
	Policy string `json:"policy"`
}

// PutPolicyRequest holds the arguments of [Client.PutPolicy].
type PutPolicyRequest struct {
	Name string `json:"name"`
	// The JSON policy document as a string
	Document string `json:"document"`
}

// CheckPolicyRequest holds the arguments of [Client.CheckPolicy].
type CheckPolicyRequest struct {
	// The JSON policy document as a string
	Document string `json:"document"`
}

// SimulateRequest holds the arguments of [Client.Simulate].
type SimulateRequest struct {
	User     string              `json:"user"`
	Action   string              `json:"action"`
	Resource string              `json:"resource"`
	Context  map[string][]string `json:"context,omitempty"`
}

// CreateIdentityProviderRequest holds the arguments of [Client.CreateIdentityProvider].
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

// PutIdentityProviderRequest holds the arguments of [Client.PutIdentityProvider].
type PutIdentityProviderRequest struct {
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

// TestIdentityProviderRequest holds the arguments of [Client.TestIdentityProvider].
type TestIdentityProviderRequest struct {
	Issuer string `json:"issuer"`
}

// DeclareDiskLostRequest holds the arguments of [Client.DeclareDiskLost].
type DeclareDiskLostRequest struct {
	DiskID string `json:"disk_id"`
}

// RebalanceRequest holds the arguments of [Client.Rebalance].
type RebalanceRequest struct {
	Running bool `json:"running"`
}

// StartMFAEnrollment: Begin two-factor enrollment.
func (c *Client) StartMFAEnrollment(ctx context.Context, req StartMfaEnrollmentRequest) (*StartMfaEnrollmentResult, error) {
	out := new(StartMfaEnrollmentResult)
	return out, c.Do(ctx, "POST", "/auth/mfa/enroll/start", nil, req, out)
}

// FinishMFAEnrollment: Confirm two-factor enrollment.
func (c *Client) FinishMFAEnrollment(ctx context.Context, req FinishMfaEnrollmentRequest) (*FinishMfaEnrollmentResult, error) {
	out := new(FinishMfaEnrollmentResult)
	return out, c.Do(ctx, "POST", "/auth/mfa/enroll/finish", nil, req, out)
}

// GetSession: Who is signed in, and what they may administer.
func (c *Client) GetSession(ctx context.Context) (*SessionInfo, error) {
	out := new(SessionInfo)
	return out, c.Do(ctx, "GET", "/auth/session", nil, nil, out)
}

// ChangePassword: Change your password.
func (c *Client) ChangePassword(ctx context.Context, req ChangePasswordRequest) error {
	return c.Do(ctx, "POST", "/auth/password", nil, req, nil)
}

// ListSignInProviders: Providers offered on the sign-in page.
func (c *Client) ListSignInProviders(ctx context.Context) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, c.Do(ctx, "GET", "/auth/providers", nil, nil, out)
}

// ListBuckets: List buckets.
func (c *Client) ListBuckets(ctx context.Context) (*ListBucketsResult, error) {
	out := new(ListBucketsResult)
	return out, c.Do(ctx, "GET", "/buckets", nil, nil, out)
}

// CreateBucket: Create a bucket.
func (c *Client) CreateBucket(ctx context.Context, req CreateBucketRequest) error {
	return c.Do(ctx, "POST", "/buckets", nil, req, nil)
}

// GetBucket: Details of a bucket.
func (c *Client) GetBucket(ctx context.Context, bucket string) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, c.Do(ctx, "GET", path("/buckets/%s", bucket), nil, nil, out)
}

// DeleteBucket: Delete an empty bucket.
func (c *Client) DeleteBucket(ctx context.Context, bucket string) error {
	return c.Do(ctx, "DELETE", path("/buckets/%s", bucket), nil, nil, nil)
}

// GetBucketPolicy: Read the bucket policy.
func (c *Client) GetBucketPolicy(ctx context.Context, bucket string) (*GetBucketPolicyResult, error) {
	out := new(GetBucketPolicyResult)
	return out, c.Do(ctx, "GET", path("/buckets/%s/policy", bucket), nil, nil, out)
}

// PutBucketPolicy: Replace the bucket policy.
func (c *Client) PutBucketPolicy(ctx context.Context, bucket string, req PutBucketPolicyRequest) error {
	return c.Do(ctx, "PUT", path("/buckets/%s/policy", bucket), nil, req, nil)
}

// DeleteBucketPolicy: Remove the bucket policy.
func (c *Client) DeleteBucketPolicy(ctx context.Context, bucket string) error {
	return c.Do(ctx, "DELETE", path("/buckets/%s/policy", bucket), nil, nil, nil)
}

// SetBucketVersioning: Turn versioning on or suspend it.
func (c *Client) SetBucketVersioning(ctx context.Context, bucket string, req SetBucketVersioningRequest) error {
	return c.Do(ctx, "PUT", path("/buckets/%s/versioning", bucket), nil, req, nil)
}

// SetBucketEncryption: Encrypt new objects on disk.
func (c *Client) SetBucketEncryption(ctx context.Context, bucket string, req SetBucketEncryptionRequest) error {
	return c.Do(ctx, "PUT", path("/buckets/%s/encryption", bucket), nil, req, nil)
}

// SetBucketObjectLock: Turn object lock on, or change the default retention.
func (c *Client) SetBucketObjectLock(ctx context.Context, bucket string, req SetBucketObjectLockRequest) error {
	return c.Do(ctx, "PUT", path("/buckets/%s/object-lock", bucket), nil, req, nil)
}

// GetBucketLifecycle: Read the lifecycle rules.
func (c *Client) GetBucketLifecycle(ctx context.Context, bucket string) (*GetBucketLifecycleResult, error) {
	out := new(GetBucketLifecycleResult)
	return out, c.Do(ctx, "GET", path("/buckets/%s/lifecycle", bucket), nil, nil, out)
}

// PutBucketLifecycle: Replace the lifecycle rules; an empty list removes them.
func (c *Client) PutBucketLifecycle(ctx context.Context, bucket string, req PutBucketLifecycleRequest) error {
	return c.Do(ctx, "PUT", path("/buckets/%s/lifecycle", bucket), nil, req, nil)
}

// PutBucketTags: Replace the tags of a bucket.
func (c *Client) PutBucketTags(ctx context.Context, bucket string, req PutBucketTagsRequest) error {
	return c.Do(ctx, "PUT", path("/buckets/%s/tags", bucket), nil, req, nil)
}

// PutBucketCors: Replace the rules for web pages of other origins; an empty list removes them.
func (c *Client) PutBucketCors(ctx context.Context, bucket string, req PutBucketCorsRequest) error {
	return c.Do(ctx, "PUT", path("/buckets/%s/cors", bucket), nil, req, nil)
}

// GetBucketNotifications: Read the notification rules and what waits to be sent.
func (c *Client) GetBucketNotifications(ctx context.Context, bucket string) (*GetBucketNotificationsResult, error) {
	out := new(GetBucketNotificationsResult)
	return out, c.Do(ctx, "GET", path("/buckets/%s/notifications", bucket), nil, nil, out)
}

// PutBucketNotifications: Replace the notification rules; the field queue is ignored.
func (c *Client) PutBucketNotifications(ctx context.Context, bucket string, req PutBucketNotificationsRequest) error {
	return c.Do(ctx, "PUT", path("/buckets/%s/notifications", bucket), nil, req, nil)
}

// GetBucketReplication: Read the replication rules and what waits to be sent.
func (c *Client) GetBucketReplication(ctx context.Context, bucket string) (*GetBucketReplicationResult, error) {
	out := new(GetBucketReplicationResult)
	return out, c.Do(ctx, "GET", path("/buckets/%s/replication", bucket), nil, nil, out)
}

// PutBucketReplication: Replace the replication rules; the field queue is ignored.
func (c *Client) PutBucketReplication(ctx context.Context, bucket string, req PutBucketReplicationRequest) error {
	return c.Do(ctx, "PUT", path("/buckets/%s/replication", bucket), nil, req, nil)
}

// SyncBucketReplication: Copy all objects again that the other side does not have.
func (c *Client) SyncBucketReplication(ctx context.Context, bucket string, req SyncBucketReplicationRequest) error {
	return c.Do(ctx, "POST", path("/buckets/%s/replication/sync", bucket), nil, req, nil)
}

// ListTargets: List web hooks and S3 servers.
func (c *Client) ListTargets(ctx context.Context) (*ListTargetsResult, error) {
	out := new(ListTargetsResult)
	return out, c.Do(ctx, "GET", "/admin/targets", nil, nil, out)
}

// CreateTarget: Add a web hook or an S3 server.
func (c *Client) CreateTarget(ctx context.Context, req CreateTargetRequest) error {
	return c.Do(ctx, "POST", "/admin/targets", nil, req, nil)
}

// PutTarget: Change a target.
func (c *Client) PutTarget(ctx context.Context, target string, req PutTargetRequest) error {
	return c.Do(ctx, "PUT", path("/admin/targets/%s", target), nil, req, nil)
}

// DeleteTarget: Remove a target that no bucket uses.
func (c *Client) DeleteTarget(ctx context.Context, target string) error {
	return c.Do(ctx, "DELETE", path("/admin/targets/%s", target), nil, nil, nil)
}

// TestTarget: Try to reach a target with its credentials.
func (c *Client) TestTarget(ctx context.Context, target string) (*TestTargetResult, error) {
	out := new(TestTargetResult)
	return out, c.Do(ctx, "POST", path("/admin/targets/%s/test", target), nil, nil, out)
}

// PutObjectTags: Replace the tags of an object.
func (c *Client) PutObjectTags(ctx context.Context, bucket string, req PutObjectTagsRequest) error {
	q := query{}
	q.set("key", req.Key)
	return c.Do(ctx, "PUT", path("/buckets/%s/object/tags", bucket), q, req, nil)
}

// ListObjectVersions: Versions of one object, newest first.
func (c *Client) ListObjectVersions(ctx context.Context, bucket string, req ListObjectVersionsRequest) (*ListObjectVersionsResult, error) {
	q := query{}
	q.set("key", req.Key)
	out := new(ListObjectVersionsResult)
	return out, c.Do(ctx, "GET", path("/buckets/%s/versions", bucket), q, nil, out)
}

// ChangeObjectVersion: Make a version the current one, or delete it for good.
func (c *Client) ChangeObjectVersion(ctx context.Context, bucket string, req ChangeObjectVersionRequest) error {
	return c.Do(ctx, "POST", path("/buckets/%s/versions", bucket), nil, req, nil)
}

// ListDeletedObjects: Objects hidden by a delete marker.
func (c *Client) ListDeletedObjects(ctx context.Context, bucket string, req ListDeletedObjectsRequest) (*ListDeletedObjectsResult, error) {
	q := query{}
	if req.Prefix != nil {
		q.set("prefix", *req.Prefix)
	}
	if req.After != nil {
		q.set("after", *req.After)
	}
	out := new(ListDeletedObjectsResult)
	return out, c.Do(ctx, "GET", path("/buckets/%s/deleted", bucket), q, nil, out)
}

// UndeleteObject: Bring a deleted object back.
func (c *Client) UndeleteObject(ctx context.Context, bucket string, req UndeleteObjectRequest) error {
	return c.Do(ctx, "POST", path("/buckets/%s/undelete", bucket), nil, req, nil)
}

// ListObjects: List one folder level.
func (c *Client) ListObjects(ctx context.Context, bucket string, req ListObjectsRequest) (*json.RawMessage, error) {
	q := query{}
	if req.Prefix != nil {
		q.set("prefix", *req.Prefix)
	}
	if req.After != nil {
		q.set("after", *req.After)
	}
	out := new(json.RawMessage)
	return out, c.Do(ctx, "GET", path("/buckets/%s/objects", bucket), q, nil, out)
}

// GetSharing: What people without an account can read.
func (c *Client) GetSharing(ctx context.Context, bucket string, req GetSharingRequest) (*GetSharingResult, error) {
	q := query{}
	if req.Key != nil {
		q.set("key", *req.Key)
	}
	out := new(GetSharingResult)
	return out, c.Do(ctx, "GET", path("/buckets/%s/sharing", bucket), q, nil, out)
}

// SetPublic: Make an object, a folder or the bucket public or private.
func (c *Client) SetPublic(ctx context.Context, bucket string, req SetPublicRequest) (*SetPublicResult, error) {
	out := new(SetPublicResult)
	return out, c.Do(ctx, "PUT", path("/buckets/%s/sharing/public", bucket), nil, req, out)
}

// CreateLink: Create a link to an object.
func (c *Client) CreateLink(ctx context.Context, bucket string, req CreateLinkRequest) (*Link, error) {
	out := new(Link)
	return out, c.Do(ctx, "POST", path("/buckets/%s/sharing/links", bucket), nil, req, out)
}

// EndLink: End a link.
func (c *Client) EndLink(ctx context.Context, bucket string, req EndLinkRequest) error {
	q := query{}
	q.set("id", req.ID)
	return c.Do(ctx, "DELETE", path("/buckets/%s/sharing/links", bucket), q, nil, nil)
}

// GetObjectDetails: Details of an object.
func (c *Client) GetObjectDetails(ctx context.Context, bucket string, req GetObjectDetailsRequest) (*json.RawMessage, error) {
	q := query{}
	q.set("key", req.Key)
	out := new(json.RawMessage)
	return out, c.Do(ctx, "GET", path("/buckets/%s/object", bucket), q, nil, out)
}

// PutObject: Upload an object (the body is its content).
func (c *Client) PutObject(ctx context.Context, bucket string, req PutObjectRequest, data io.Reader, size int64) (*PutObjectResult, error) {
	q := query{}
	q.set("key", req.Key)
	if req.Overwrite != nil {
		q.set("overwrite", *req.Overwrite)
	}
	out := new(PutObjectResult)
	return out, c.upload(ctx, "PUT", path("/buckets/%s/object", bucket), q, data, size, out)
}

// GetObject: Download an object.
func (c *Client) GetObject(ctx context.Context, bucket string, req GetObjectRequest) (io.ReadCloser, error) {
	q := query{}
	q.set("key", req.Key)
	if req.Version != nil {
		q.set("version", *req.Version)
	}
	return c.stream(ctx, "GET", path("/buckets/%s/download", bucket), q)
}

// DeleteObjects: Delete keys or a whole prefix, up to 500 objects per call.
func (c *Client) DeleteObjects(ctx context.Context, bucket string, req DeleteObjectsRequest) error {
	return c.Do(ctx, "POST", path("/buckets/%s/delete", bucket), nil, req, nil)
}

// ListUploads: Unfinished multipart uploads.
func (c *Client) ListUploads(ctx context.Context, bucket string) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, c.Do(ctx, "GET", path("/buckets/%s/uploads", bucket), nil, nil, out)
}

// BeginUpload: Begin to upload a large object in parts.
func (c *Client) BeginUpload(ctx context.Context, bucket string, req BeginUploadRequest) (*BeginUploadResult, error) {
	out := new(BeginUploadResult)
	return out, c.Do(ctx, "POST", path("/buckets/%s/uploads", bucket), nil, req, out)
}

// AbortUpload: Abort a multipart upload.
func (c *Client) AbortUpload(ctx context.Context, bucket string, req AbortUploadRequest) error {
	q := query{}
	q.set("key", req.Key)
	q.set("id", req.ID)
	return c.Do(ctx, "DELETE", path("/buckets/%s/uploads", bucket), q, nil, nil)
}

// UploadPart: Upload one part (the body is its content): 5 MiB to 5 GiB, the last may be smaller.
func (c *Client) UploadPart(ctx context.Context, bucket string, req UploadPartRequest, data io.Reader, size int64) (*UploadPartResult, error) {
	q := query{}
	q.set("key", req.Key)
	q.set("id", req.ID)
	q.set("part", req.Part)
	out := new(UploadPartResult)
	return out, c.upload(ctx, "PUT", path("/buckets/%s/uploads/part", bucket), q, data, size, out)
}

// CompleteUpload: Make an object of the parts.
func (c *Client) CompleteUpload(ctx context.Context, bucket string, req CompleteUploadRequest) (*CompleteUploadResult, error) {
	out := new(CompleteUploadResult)
	return out, c.Do(ctx, "POST", path("/buckets/%s/uploads/complete", bucket), nil, req, out)
}

// ListUsers: List users.
func (c *Client) ListUsers(ctx context.Context) (*ListUsersResult, error) {
	out := new(ListUsersResult)
	return out, c.Do(ctx, "GET", "/iam/users", nil, nil, out)
}

// CreateUser: Create a user.
func (c *Client) CreateUser(ctx context.Context, req CreateUserRequest) error {
	return c.Do(ctx, "POST", "/iam/users", nil, req, nil)
}

// GetUser: Details of a user.
func (c *Client) GetUser(ctx context.Context, user string) (*UserDetail, error) {
	out := new(UserDetail)
	return out, c.Do(ctx, "GET", path("/iam/users/%s", user), nil, nil, out)
}

// DeleteUser: Delete a user.
func (c *Client) DeleteUser(ctx context.Context, user string) error {
	return c.Do(ctx, "DELETE", path("/iam/users/%s", user), nil, nil, nil)
}

// SetUserStatus: Enable or disable a user.
func (c *Client) SetUserStatus(ctx context.Context, user string, req SetUserStatusRequest) error {
	return c.Do(ctx, "POST", path("/iam/users/%s/status", user), nil, req, nil)
}

// SetUserPassword: Set a user's password.
func (c *Client) SetUserPassword(ctx context.Context, user string, req SetUserPasswordRequest) error {
	return c.Do(ctx, "POST", path("/iam/users/%s/password", user), nil, req, nil)
}

// ResetUserMFA: Remove a user's second factor.
func (c *Client) ResetUserMFA(ctx context.Context, user string) error {
	return c.Do(ctx, "POST", path("/iam/users/%s/mfa/reset", user), nil, nil, nil)
}

// AttachUserPolicy: Attach a policy.
func (c *Client) AttachUserPolicy(ctx context.Context, user string, req AttachUserPolicyRequest) error {
	return c.Do(ctx, "POST", path("/iam/users/%s/policies", user), nil, req, nil)
}

// DetachUserPolicy: Detach a policy.
func (c *Client) DetachUserPolicy(ctx context.Context, user string, policy string) error {
	return c.Do(ctx, "DELETE", path("/iam/users/%s/policies/%s", user, policy), nil, nil, nil)
}

// ListUserSessions: Open sessions of a user.
func (c *Client) ListUserSessions(ctx context.Context, user string) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, c.Do(ctx, "GET", path("/iam/users/%s/sessions", user), nil, nil, out)
}

// EndSession: End a session.
func (c *Client) EndSession(ctx context.Context, sessionId string) error {
	return c.Do(ctx, "DELETE", path("/iam/sessions/%s", sessionId), nil, nil, nil)
}

// ListUserKeys: List a user's access keys.
func (c *Client) ListUserKeys(ctx context.Context, user string) (*ListUserKeysResult, error) {
	out := new(ListUserKeysResult)
	return out, c.Do(ctx, "GET", path("/iam/users/%s/keys", user), nil, nil, out)
}

// CreateKey: Create an access key or service account.
func (c *Client) CreateKey(ctx context.Context, user string, req CreateKeyRequest) (*NewAccessKey, error) {
	out := new(NewAccessKey)
	return out, c.Do(ctx, "POST", path("/iam/users/%s/keys", user), nil, req, out)
}

// SetKeyStatus: Enable or disable a key.
func (c *Client) SetKeyStatus(ctx context.Context, keyId string, req SetKeyStatusRequest) error {
	return c.Do(ctx, "POST", path("/iam/keys/%s/status", keyId), nil, req, nil)
}

// DeleteKey: Delete a key.
func (c *Client) DeleteKey(ctx context.Context, keyId string) error {
	return c.Do(ctx, "DELETE", path("/iam/keys/%s", keyId), nil, nil, nil)
}

// ListGroups: List groups.
func (c *Client) ListGroups(ctx context.Context) (*ListGroupsResult, error) {
	out := new(ListGroupsResult)
	return out, c.Do(ctx, "GET", "/iam/groups", nil, nil, out)
}

// CreateGroup: Create a group.
func (c *Client) CreateGroup(ctx context.Context, req CreateGroupRequest) error {
	return c.Do(ctx, "POST", "/iam/groups", nil, req, nil)
}

// GetGroup: Details of a group.
func (c *Client) GetGroup(ctx context.Context, group string) (*Group, error) {
	out := new(Group)
	return out, c.Do(ctx, "GET", path("/iam/groups/%s", group), nil, nil, out)
}

// DeleteGroup: Delete a group.
func (c *Client) DeleteGroup(ctx context.Context, group string) error {
	return c.Do(ctx, "DELETE", path("/iam/groups/%s", group), nil, nil, nil)
}

// AddGroupMember: Add a member.
func (c *Client) AddGroupMember(ctx context.Context, group string, req AddGroupMemberRequest) error {
	return c.Do(ctx, "POST", path("/iam/groups/%s/members", group), nil, req, nil)
}

// RemoveGroupMember: Remove a member.
func (c *Client) RemoveGroupMember(ctx context.Context, group string, user string) error {
	return c.Do(ctx, "DELETE", path("/iam/groups/%s/members/%s", group, user), nil, nil, nil)
}

// AttachGroupPolicy: Attach a policy.
func (c *Client) AttachGroupPolicy(ctx context.Context, group string, req AttachGroupPolicyRequest) error {
	return c.Do(ctx, "POST", path("/iam/groups/%s/policies", group), nil, req, nil)
}

// DetachGroupPolicy: Detach a policy.
func (c *Client) DetachGroupPolicy(ctx context.Context, group string, policy string) error {
	return c.Do(ctx, "DELETE", path("/iam/groups/%s/policies/%s", group, policy), nil, nil, nil)
}

// ListPolicies: List policies.
func (c *Client) ListPolicies(ctx context.Context) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, c.Do(ctx, "GET", "/iam/policies", nil, nil, out)
}

// PutPolicy: Create or change a policy.
func (c *Client) PutPolicy(ctx context.Context, req PutPolicyRequest) error {
	return c.Do(ctx, "POST", "/iam/policies", nil, req, nil)
}

// GetPolicy: A policy with its versions.
func (c *Client) GetPolicy(ctx context.Context, policy string) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, c.Do(ctx, "GET", path("/iam/policies/%s", policy), nil, nil, out)
}

// DeletePolicy: Delete a policy.
func (c *Client) DeletePolicy(ctx context.Context, policy string) error {
	return c.Do(ctx, "DELETE", path("/iam/policies/%s", policy), nil, nil, nil)
}

// CheckPolicy: Check a document without saving.
func (c *Client) CheckPolicy(ctx context.Context, req CheckPolicyRequest) (*CheckPolicyResult, error) {
	out := new(CheckPolicyResult)
	return out, c.Do(ctx, "POST", "/iam/policy-check", nil, req, out)
}

// GetPolicyCatalogue: Known actions, conditions and operators.
func (c *Client) GetPolicyCatalogue(ctx context.Context) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, c.Do(ctx, "GET", "/iam/policy-catalogue", nil, nil, out)
}

// Simulate: Would this request be allowed?.
func (c *Client) Simulate(ctx context.Context, req SimulateRequest) (*SimulateResult, error) {
	out := new(SimulateResult)
	return out, c.Do(ctx, "POST", "/iam/simulate", nil, req, out)
}

// ListIdentityProviders: List providers.
func (c *Client) ListIdentityProviders(ctx context.Context) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, c.Do(ctx, "GET", "/iam/identity-providers", nil, nil, out)
}

// CreateIdentityProvider: Add a provider.
func (c *Client) CreateIdentityProvider(ctx context.Context, req CreateIdentityProviderRequest) error {
	return c.Do(ctx, "POST", "/iam/identity-providers", nil, req, nil)
}

// GetIdentityProvider: A provider.
func (c *Client) GetIdentityProvider(ctx context.Context, provider string) (*Provider, error) {
	out := new(Provider)
	return out, c.Do(ctx, "GET", path("/iam/identity-providers/%s", provider), nil, nil, out)
}

// PutIdentityProvider: Change a provider.
func (c *Client) PutIdentityProvider(ctx context.Context, provider string, req PutIdentityProviderRequest) error {
	return c.Do(ctx, "PUT", path("/iam/identity-providers/%s", provider), nil, req, nil)
}

// DeleteIdentityProvider: Remove a provider.
func (c *Client) DeleteIdentityProvider(ctx context.Context, provider string) error {
	return c.Do(ctx, "DELETE", path("/iam/identity-providers/%s", provider), nil, nil, nil)
}

// TestIdentityProvider: Read a provider's configuration.
func (c *Client) TestIdentityProvider(ctx context.Context, req TestIdentityProviderRequest) error {
	return c.Do(ctx, "POST", "/iam/identity-provider-test", nil, req, nil)
}

// GetSecurityOverview: Findings for the security center.
func (c *Client) GetSecurityOverview(ctx context.Context) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, c.Do(ctx, "GET", "/security/overview", nil, nil, out)
}

// ListAllKeys: Every access key.
func (c *Client) ListAllKeys(ctx context.Context) (*ListAllKeysResult, error) {
	out := new(ListAllKeysResult)
	return out, c.Do(ctx, "GET", "/security/keys", nil, nil, out)
}

// ListAllSessions: Every open session.
func (c *Client) ListAllSessions(ctx context.Context) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, c.Do(ctx, "GET", "/security/sessions", nil, nil, out)
}

// GetSystemInfo: Version and disks of this node.
func (c *Client) GetSystemInfo(ctx context.Context) (*json.RawMessage, error) {
	out := new(json.RawMessage)
	return out, c.Do(ctx, "GET", "/system/info", nil, nil, out)
}

// GetCluster: Nodes, disks and repairs.
func (c *Client) GetCluster(ctx context.Context) (*Cluster, error) {
	out := new(Cluster)
	return out, c.Do(ctx, "GET", "/cluster", nil, nil, out)
}

// DeclareDiskLost: Declare a missing disk lost.
func (c *Client) DeclareDiskLost(ctx context.Context, req DeclareDiskLostRequest) error {
	return c.Do(ctx, "POST", "/cluster/lost-disks", nil, req, nil)
}

// RemoveNode: Remove a stopped node.
func (c *Client) RemoveNode(ctx context.Context, node string) error {
	return c.Do(ctx, "DELETE", path("/cluster/nodes/%s", node), nil, nil, nil)
}

// CheckDisks: Check all stored data now.
func (c *Client) CheckDisks(ctx context.Context) error {
	return c.Do(ctx, "POST", "/cluster/scrub", nil, nil, nil)
}

// Rebalance: Start or stop moving data to disks and nodes that were added.
func (c *Client) Rebalance(ctx context.Context, req RebalanceRequest) error {
	return c.Do(ctx, "POST", "/cluster/rebalance", nil, req, nil)
}
