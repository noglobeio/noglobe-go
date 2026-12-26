# Upgrading from 0.4

Version 0.4 of this library was only for the management API. A program signed in with a user name, a password and a
code from an authenticator app, and used an S3 SDK for files. Version 0.5 is new from the ground up:

- **No login.** An access key signs each request. There is no session that ends in the middle of a job, nothing to
  sign out of, and no password of a person in a program.
- **Files.** `noglobe.Client` uploads, downloads and lists, lets files end by themselves, and makes links for people.
- **Two types.** `noglobe.Client` is for files, `noglobe.Admin` for administration. In 0.4, `Client` was for administration.
- **Clearer names**, the same in all languages.

Version 0.4 of the library also works with a server of version 0.5, so update the server first and your programs
when you have time. Version 0.5 of the library needs a server of version 0.5.

## Step by step

1. **Update the server** to 0.5. In a cluster, update all nodes.
2. **Make an access key.** For files: open the bucket and press **Connect an application**. For administration: a key
   with [its own policy](Administration.md#the-key) that names the `iam:` or `admin:` rights which the program needs. A
   personal key of an administrator is not enough.
3. **Raise Go** to 1.23 or newer, and then the library:

   ```sh
   go get github.com/noglobeio/noglobe-go@latest
   go mod tidy
   ```

4. **Replace `New` and `Login`**, and delete `Logout` and everything about passwords and codes:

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
   	admin, err := noglobe.NewAdmin(noglobe.Config{
   		Endpoint:  "https://files.example.com",
   		AccessKey: os.Getenv("NOGLOBE_ACCESS_KEY"),
   		SecretKey: os.Getenv("NOGLOBE_SECRET_KEY"),
   	})
   	if err != nil {
   		log.Fatal(err)
   	}
   	buckets, err := admin.ListBuckets(context.Background())
   	if err != nil {
   		log.Fatal(err)
   	}
   	fmt.Println(len(buckets.Buckets), "buckets")
   }
   ```

   ```text
   1 buckets
   ```

5. **Rename the calls** with the tables below. The compiler finds every place.
6. **Look at uploads.** `PutObject` refused to replace a file unless you said so. `Client.Upload` replaces it unless
   you set `NoOverwrite`. The compiler cannot find this one.
7. **Delete the old user** or its password, if it was only for the program.

## The client

| 0.4 | 0.5 |
|---|---|
| `noglobe.New(address, httpClient)` | `noglobe.NewAdmin(noglobe.Config{…})`, with `HTTPClient` in it |
| `Client` | `Admin` |
| `Login`, `Logout`, `SecondFactor`, `TOTP` | gone: the access key signs each request |
| `StartMFAEnrollment`, `FinishMFAEnrollment`, `GetSession`, `ChangePassword`, `ListSignInProviders` | gone: people do this in the console |
| `S3Settings` | gone: use `noglobe.NewClient` for files. An S3 SDK needs the address, the region, the two parts of the key, and path-style addresses |
| `IsCode(err, "AccessDenied")` | `errors.As` with a `*noglobe.Error`, then compare its `Code`: [example](Errors-and-retries.md#two-kinds-of-errors) |
| `Error` | the same, and new: `RequestID` |
| `Ptr`, `Do` | the same. `Do` is a method of `Admin` |

## Files

These calls are now in `noglobe.Client`, see [Files](Files.md):

| 0.4 | 0.5 |
|---|---|
| `PutObject` | `Client.Upload`, `Client.UploadFile`. The code for an existing file is `PreconditionFailed`, no longer `ObjectExists` |
| `GetObject` | `Client.Download`, `Client.DownloadFile`. For an older version of a file use an S3 SDK |
| `GetObjectDetails` | `Client.GetInfo` |
| `ListObjects` | `Client.List`: all files under a prefix, not one folder at a time |
| `BeginUpload`, `UploadPart`, `CompleteUpload` | gone: one upload takes up to 5 GiB; for more use an S3 SDK |

## Calls with a new name

They are in `noglobe.Admin`. The names of their argument types changed in the same way: `CreateKeyRequest` is now
`CreateAccessKeyRequest`.

| 0.4 | 0.5 |
|---|---|
| `PutBucketPolicy` | `SetBucketPolicy` |
| `PutBucketLifecycle` | `SetBucketLifecycle` |
| `PutBucketTags` | `SetBucketTags` |
| `PutBucketCors` | `SetBucketCors` |
| `PutBucketNotifications` | `SetBucketNotifications` |
| `PutBucketReplication` | `SetBucketReplication` |
| `PutTarget` | `UpdateTarget` |
| `PutObjectTags` | `SetObjectTags` |
| `UndeleteObject` | `RestoreDeletedObject` |
| `SetPublic` | `SetPublicAccess` |
| `CreateLink` | `CreateShareLink` |
| `EndLink` | `DeleteShareLink` |
| `ListUploads` | `ListUnfinishedUploads` |
| `EndSession` | `DeleteSession` |
| `ListUserKeys` | `ListUserAccessKeys` |
| `CreateKey` | `CreateAccessKey` |
| `SetKeyStatus` | `SetAccessKeyStatus` |
| `DeleteKey` | `DeleteAccessKey` |
| `PutPolicy` | `SetPolicy` |
| `CheckPolicy` | `ValidatePolicy` |
| `Simulate` | `SimulatePolicy` |
| `PutIdentityProvider` | `UpdateIdentityProvider` |
| `ListAllKeys` | `ListAccessKeys` |
| `ListAllSessions` | `ListSessions` |
| `CheckDisks` | `StartDiskCheck` |
| `Rebalance` | `SetRebalancing` |

`Client.CreateLink` of 0.4 made a link that the server knows and can end alone. That is now `Admin.CreateShareLink`. The
new `Client.CreateLink` is [another kind](Links.md#end-a-link-early).

All other calls have the same name in `noglobe.Admin`: see [all calls](Administration.md#all-calls).
