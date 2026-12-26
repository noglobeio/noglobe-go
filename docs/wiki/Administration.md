# Administration

`noglobe.Admin` does from a program what an administrator does in the console: make buckets, users, access keys
and policies, and look after the cluster. Use it for scripts that prepare a new application or a new server. An
application that only stores files needs `noglobe.Client`, not this.

- [The key](#the-key)
- [Prepare everything for an application](#prepare-everything-for-an-application)
- [Look around](#look-around)
- [Switch a key off](#switch-a-key-off)
- [How the calls are made](#how-the-calls-are-made)
- [All calls](#all-calls)
- [Any other call](#any-other-call)

## The key

For **buckets and what is in them**, a key may do here what it may do with files: the rights begin with `s3:`.

For **people, policies and the deployment**, the key needs a policy of its own that names rights beginning with
`iam:` or `admin:`. A key without such a policy gets `AccessDenied`, even if it belongs to an administrator.

To make one, sign in to the console as somebody who has these rights, with a second factor. Under **My access
keys** press **Create access key**, choose the type **Service account**, let it expire, and give it a policy. This
one is enough for the example below:

```json
{ "Version": "2012-10-17",
  "Statement": [
    { "Effect": "Allow",
      "Action": ["s3:CreateBucket", "s3:PutLifecycleConfiguration", "iam:CreateUser", "iam:CreatePolicy",
                 "iam:AttachUserPolicy", "iam:CreateServiceAccount"],
      "Resource": "*" }] }
```

- Such a key works without a second factor. Store it like the password of an administrator, and never give it to
  an application that stores files.
- It can do only what both its policy and its user may do.
- It cannot change the user to whom it belongs, and cannot give anybody rights over people or the deployment
  that it does not have.

All rights and how policies are written:
[Users and policies](https://noglobe.io/docs/users-and-policies.html).

## Prepare everything for an application

This program makes a bucket whose folder `inbox/` is emptied by a rule, a user for the application, and an access
key that can only store and read files in this bucket:

```go
// main.go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/noglobeio/noglobe-go"
)

const policy = `{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:PutObject", "s3:GetObject"],
    "Resource": "arn:aws:s3:::statements/*"
  }]
}`

func main() {
	ctx := context.Background()
	admin, err := noglobe.NewAdmin(noglobe.Config{
		Endpoint:  "https://files.example.com",
		AccessKey: os.Getenv("NOGLOBE_ACCESS_KEY"),
		SecretKey: os.Getenv("NOGLOBE_SECRET_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}

	err = admin.CreateBucket(ctx, noglobe.CreateBucketRequest{Name: "statements"})
	if err != nil && !exists(err) {
		log.Fatal(err)
	}

	// Files in inbox/ are deleted after 7 days. This replaces all rules of the bucket.
	err = admin.SetBucketLifecycle(ctx, "statements", noglobe.SetBucketLifecycleRequest{
		Rules: []noglobe.LifecycleRule{{
			ID: "empty-inbox", Enabled: true, Prefix: "inbox/", ExpireDays: noglobe.Ptr(int64(7)),
		}},
	})
	if err != nil {
		log.Fatal(err)
	}

	// The policy is the most that the user may do.
	err = admin.SetPolicy(ctx, noglobe.SetPolicyRequest{Name: "statement-files", Document: policy})
	if err != nil {
		log.Fatal(err)
	}
	// A user without a password cannot sign in, only own keys.
	err = admin.CreateUser(ctx, noglobe.CreateUserRequest{Name: "statement-mailer", Policies: []string{"statement-files"}})
	if err != nil && !exists(err) {
		log.Fatal(err)
	}

	key, err := admin.CreateAccessKey(ctx, "statement-mailer", noglobe.CreateAccessKeyRequest{
		Description: noglobe.Ptr("statement mailer in production"),
		Policy:      noglobe.Ptr(policy),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("NOGLOBE_ACCESS_KEY=" + key.AccessKeyID)
	fmt.Println("NOGLOBE_SECRET_KEY=" + key.SecretKey)
}

// exists tells whether the server refused something because it is there already.
func exists(err error) bool {
	var refused *noglobe.Error
	return errors.As(err, &refused) &&
		(refused.Code == "BucketAlreadyOwnedByYou" || refused.Code == "EntityAlreadyExists")
}
```

```text
NOGLOBE_ACCESS_KEY=NK…
NOGLOBE_SECRET_KEY=…
```

The secret key is in this answer only; the server never shows it again. Put it where your application finds its
secrets, not into a log. If the program runs again, everything stays as it is, but it makes one more key.

## Look around

This program needs a key with `s3:ListAllMyBuckets`, `s3:ListBucket`, `iam:ListAccessKeys`, `iam:SimulatePolicy` and
`admin:ServerInfo`:

```go
// main.go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/noglobeio/noglobe-go"
)

func main() {
	ctx := context.Background()
	admin, err := noglobe.NewAdmin(noglobe.Config{
		Endpoint:  "https://files.example.com",
		AccessKey: os.Getenv("NOGLOBE_ACCESS_KEY"),
		SecretKey: os.Getenv("NOGLOBE_SECRET_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}

	// Buckets and how full they are.
	buckets, err := admin.ListBuckets(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, b := range buckets.Buckets {
		fmt.Printf("%s: %d files, %d bytes\n", b.Name, b.Objects, b.Bytes)
	}

	// Keys that end within 30 days. Times are Unix seconds.
	keys, err := admin.ListAccessKeys(ctx)
	if err != nil {
		log.Fatal(err)
	}
	soon := time.Now().AddDate(0, 0, 30).Unix()
	for _, k := range keys.Keys {
		if k.ExpiresAt != nil && *k.ExpiresAt < soon {
			fmt.Println("ends soon:", k.Owner, k.Description)
		}
	}

	// Why does it say AccessDenied?
	answer, err := admin.SimulatePolicy(ctx, noglobe.SimulatePolicyRequest{
		User: "statement-mailer", Action: "s3:DeleteObject", Resource: "arn:aws:s3:::statements/2026/12/customer-1842.pdf",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("may delete files:", answer.Allowed)

	// Some answers are JSON as it came: take what you need.
	raw, err := admin.GetSystemInfo(ctx)
	if err != nil {
		log.Fatal(err)
	}
	var system struct{ Version string }
	if err := json.Unmarshal(*raw, &system); err != nil {
		log.Fatal(err)
	}
	fmt.Println("server version", system.Version)
}
```

```text
statements: 0 files, 0 bytes
ends soon: statement-mailer an old key
may delete files: false
server version …
```

`SimulatePolicy` asks what the policies of a **user** allow. A key with a policy of its own may do less.

## Switch a key off

If a secret key was seen by somebody, switch the key off at once; it can be switched on again. All
[links](Links.md) made with it stop working. The program takes the access key as an argument and needs the right
`iam:UpdateAccessKey`:

```go
// main.go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/noglobeio/noglobe-go"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("which key?")
	}
	admin, err := noglobe.NewAdmin(noglobe.Config{
		Endpoint:  "https://files.example.com",
		AccessKey: os.Getenv("NOGLOBE_ACCESS_KEY"),
		SecretKey: os.Getenv("NOGLOBE_SECRET_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}
	err = admin.SetAccessKeyStatus(context.Background(), os.Args[1], noglobe.SetAccessKeyStatusRequest{Status: "inactive"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("the key is off")
}
```

```sh
go run . NK...
```

```text
the key is off
```

`Status: "active"` switches it on, and `DeleteAccessKey` deletes it for good. To replace a key without a pause, make
the new one, give it to the application, and then switch the old one off. Links made with the old one end then.

## How the calls are made

- What is in the path of the call comes first, such as the bucket or the user. Everything else is in one struct
  with the name of the call and `Request`.
- Optional fields are pointers, so that "not given" and "zero" are different. `noglobe.Ptr` makes a pointer:
  `noglobe.Ptr(true)`.
- The verbs mean the same everywhere: `Create` makes something new, `Update` changes it, `Set` replaces a setting
  as a whole, `Add` and `Remove` are for members of groups, `Attach` and `Detach` for policies.
- `Set…` replaces everything. To add one rule, get the rules, add yours, and set them all.
- Calls that return `*json.RawMessage` give the JSON of the server as it came.
- Times are Unix seconds: `time.Unix(key.CreatedAt, 0)`.
- Only calls that read are [tried again](Errors-and-retries.md#what-is-tried-again) by themselves.

## All calls

Each takes a `context.Context` first. What the fields mean is in the
[API reference](https://noglobe.io/docs/api-reference.html) of the server.

### Buckets

| Call | Does | Returns |
|---|---|---|
| `ListBuckets()` | List buckets | `*ListBucketsResult` |
| `CreateBucket(CreateBucketRequest)` | Create a bucket | – |
| `GetBucket(bucket)` | Details of a bucket | `*json.RawMessage` |
| `DeleteBucket(bucket)` | Delete an empty bucket | – |
| `SetBucketVersioning(bucket, SetBucketVersioningRequest)` | Turn versioning on or suspend it | – |
| `SetBucketEncryption(bucket, SetBucketEncryptionRequest)` | Encrypt new objects on disk | – |
| `SetBucketObjectLock(bucket, SetBucketObjectLockRequest)` | Turn object lock on, or change the default retention | – |
| `GetBucketLifecycle(bucket)` | Read the lifecycle rules | `*GetBucketLifecycleResult` |
| `SetBucketLifecycle(bucket, SetBucketLifecycleRequest)` | Replace the lifecycle rules; an empty list removes them | – |
| `SetBucketTags(bucket, SetBucketTagsRequest)` | Replace the tags of a bucket | – |
| `SetBucketCors(bucket, SetBucketCorsRequest)` | Replace the rules for web pages of other origins; an empty list removes them | – |
| `GetBucketPolicy(bucket)` | Read the bucket policy | `*GetBucketPolicyResult` |
| `SetBucketPolicy(bucket, SetBucketPolicyRequest)` | Replace the bucket policy | – |
| `DeleteBucketPolicy(bucket)` | Remove the bucket policy | – |

### Files, versions and unfinished uploads

| Call | Does | Returns |
|---|---|---|
| `SetObjectTags(bucket, SetObjectTagsRequest)` | Replace the tags of an object | – |
| `DeleteObjects(bucket, DeleteObjectsRequest)` | Delete up to 1000 keys, or a folder: repeat it while more is true | `*DeleteObjectsResult` |
| `ListObjectVersions(bucket, ListObjectVersionsRequest)` | Versions of one object, newest first | `*ListObjectVersionsResult` |
| `ChangeObjectVersion(bucket, ChangeObjectVersionRequest)` | Make a version the current one, or delete it for good | – |
| `ListDeletedObjects(bucket, ListDeletedObjectsRequest)` | Objects hidden by a delete marker | `*ListDeletedObjectsResult` |
| `RestoreDeletedObject(bucket, RestoreDeletedObjectRequest)` | Bring a deleted object back | – |
| `ListUnfinishedUploads(bucket)` | Unfinished multipart uploads | `*json.RawMessage` |
| `AbortUpload(bucket, AbortUploadRequest)` | Abort a multipart upload | – |

### Sharing

| Call | Does | Returns |
|---|---|---|
| `GetSharing(bucket, GetSharingRequest)` | What people without an account can read | `*GetSharingResult` |
| `SetPublicAccess(bucket, SetPublicAccessRequest)` | Make an object, a folder or the bucket public or private | `*SetPublicAccessResult` |
| `CreateShareLink(bucket, CreateShareLinkRequest)` | Create a link to an object | `*Link` |
| `DeleteShareLink(bucket, DeleteShareLinkRequest)` | End a link | – |

### Notifications and replication

| Call | Does | Returns |
|---|---|---|
| `ListTargets()` | List web hooks and S3 servers | `*ListTargetsResult` |
| `CreateTarget(CreateTargetRequest)` | Add a web hook or an S3 server | – |
| `UpdateTarget(target, UpdateTargetRequest)` | Change a target | – |
| `DeleteTarget(target)` | Remove a target that no bucket uses | – |
| `TestTarget(target)` | Try to reach a target with its credentials | `*TestTargetResult` |
| `GetBucketNotifications(bucket)` | Read the notification rules and what waits to be sent | `*GetBucketNotificationsResult` |
| `SetBucketNotifications(bucket, SetBucketNotificationsRequest)` | Replace the notification rules; the field queue is ignored | – |
| `GetBucketReplication(bucket)` | Read the replication rules and what waits to be sent | `*GetBucketReplicationResult` |
| `SetBucketReplication(bucket, SetBucketReplicationRequest)` | Replace the replication rules; the field queue is ignored | – |
| `SyncBucketReplication(bucket, SyncBucketReplicationRequest)` | Copy all objects again that the other side does not have | – |

### Users

| Call | Does | Returns |
|---|---|---|
| `ListUsers()` | List users | `*ListUsersResult` |
| `CreateUser(CreateUserRequest)` | Create a user | – |
| `GetUser(user)` | Details of a user | `*UserDetail` |
| `DeleteUser(user)` | Delete a user | – |
| `SetUserStatus(user, SetUserStatusRequest)` | Enable or disable a user | – |
| `SetUserPassword(user, SetUserPasswordRequest)` | Set a user's password | – |
| `ResetUserMFA(user)` | Remove a user's second factor | – |
| `AttachUserPolicy(user, AttachUserPolicyRequest)` | Attach a policy | – |
| `DetachUserPolicy(user, policy)` | Detach a policy | – |

### Access keys and sessions

| Call | Does | Returns |
|---|---|---|
| `ListAccessKeys()` | Every access key | `*ListAccessKeysResult` |
| `ListUserAccessKeys(user)` | List a user's access keys | `*ListUserAccessKeysResult` |
| `CreateAccessKey(user, CreateAccessKeyRequest)` | Create an access key or service account | `*NewAccessKey` |
| `SetAccessKeyStatus(keyID, SetAccessKeyStatusRequest)` | Enable or disable a key | – |
| `DeleteAccessKey(keyID)` | Delete a key | – |
| `ListSessions()` | Every open session | `*json.RawMessage` |
| `ListUserSessions(user)` | Open sessions of a user | `*json.RawMessage` |
| `DeleteSession(sessionID)` | End a session | – |

### Groups

| Call | Does | Returns |
|---|---|---|
| `ListGroups()` | List groups | `*ListGroupsResult` |
| `CreateGroup(CreateGroupRequest)` | Create a group | – |
| `GetGroup(group)` | Details of a group | `*Group` |
| `DeleteGroup(group)` | Delete a group | – |
| `AddGroupMember(group, AddGroupMemberRequest)` | Add a member | – |
| `RemoveGroupMember(group, user)` | Remove a member | – |
| `AttachGroupPolicy(group, AttachGroupPolicyRequest)` | Attach a policy | – |
| `DetachGroupPolicy(group, policy)` | Detach a policy | – |

### Policies

| Call | Does | Returns |
|---|---|---|
| `ListPolicies()` | List policies | `*json.RawMessage` |
| `GetPolicy(policy)` | A policy with its versions | `*json.RawMessage` |
| `SetPolicy(SetPolicyRequest)` | Create or change a policy | – |
| `DeletePolicy(policy)` | Delete a policy | – |
| `ValidatePolicy(ValidatePolicyRequest)` | Check a document without saving | `*ValidatePolicyResult` |
| `SimulatePolicy(SimulatePolicyRequest)` | Would this request be allowed | `*SimulatePolicyResult` |
| `GetPolicyCatalogue()` | Known actions, conditions and operators | `*json.RawMessage` |

### Single sign-on

| Call | Does | Returns |
|---|---|---|
| `ListIdentityProviders()` | List providers | `*json.RawMessage` |
| `GetIdentityProvider(provider)` | A provider | `*Provider` |
| `CreateIdentityProvider(CreateIdentityProviderRequest)` | Add a provider | – |
| `UpdateIdentityProvider(provider, UpdateIdentityProviderRequest)` | Change a provider | – |
| `DeleteIdentityProvider(provider)` | Remove a provider | – |
| `TestIdentityProvider(TestIdentityProviderRequest)` | Read a provider's configuration | – |

### The deployment

| Call | Does | Returns |
|---|---|---|
| `GetSystemInfo()` | Version and disks of this node | `*json.RawMessage` |
| `GetSecurityOverview()` | Findings for the security center | `*json.RawMessage` |
| `GetCluster()` | Nodes, disks and repairs | `*Cluster` |
| `RemoveNode(node)` | Remove a stopped node | – |
| `DeclareDiskLost(DeclareDiskLostRequest)` | Declare a missing disk lost | – |
| `StartDiskCheck()` | Check all stored data now | – |
| `SetRebalancing(SetRebalancingRequest)` | Start or stop moving data to disks and nodes that were added | – |

`SetBucketObjectLock` turns object lock on. With `Default`, new files are locked for this time by themselves:
`&noglobe.SetBucketObjectLockDefault{Mode: "GOVERNANCE", Period: 30}` means 30 days. Without `Default`, there is no such
time, and one that was set before is removed. Object lock can never be turned off again.

## Any other call

```text
Do(ctx, method, path string, query map[string][]string, body, out any) error
```

`Do` makes any call of the [management API](https://noglobe.io/docs/console-api.html), also one that is newer than
your version of the library. The path comes after `/_noglobe/v1`. `body` is sent as JSON, and the answer is read
into `out`; both may be `nil`. This example needs the right `s3:ListBucket`:

```go
// main.go
package main

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"

	"github.com/noglobeio/noglobe-go"
)

func main() {
	admin, err := noglobe.NewAdmin(noglobe.Config{
		Endpoint:  "https://files.example.com",
		AccessKey: os.Getenv("NOGLOBE_ACCESS_KEY"),
		SecretKey: os.Getenv("NOGLOBE_SECRET_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}

	var bucket struct {
		Name string
		Tags map[string]string
	}
	path := "/buckets/" + url.PathEscape("statements")
	if err := admin.Do(context.Background(), "GET", path, nil, nil, &bucket); err != nil {
		log.Fatal(err)
	}
	fmt.Println(bucket.Name, "has", len(bucket.Tags), "tags")
}
```

```text
statements has 0 tags
```

Names in the path have to be percent-encoded, as `url.PathEscape` does. The path has no `?`: parameters go into
`query`.
