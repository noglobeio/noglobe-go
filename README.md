# noglobe client for Go

[noglobe](https://noglobe.io) is open-source object storage for your own servers, with an
S3-compatible API and a web console. This library is for its management API: buckets,
users, access keys, policies, replication, the cluster. It covers everything the console
can do.

## Install

Go 1.22 or newer. No dependencies.

```sh
go get github.com/noglobeio/noglobe-go
```

## Example

```go
c, err := noglobe.New("https://storage.example.com", nil)
if err != nil { ... }
_, err = c.Login(ctx, "admin", os.Getenv("PASSWORD"), &noglobe.SecondFactor{Secret: os.Getenv("TOTP_SECRET")})
defer c.Logout(ctx)

err = c.CreateBucket(ctx, noglobe.CreateBucketRequest{Name: "photos", Versioning: noglobe.Ptr(true)})
err = c.CreateUser(ctx, noglobe.CreateUserRequest{Name: "website", Policies: []string{"ReadOnly"}})
key, err := c.CreateKey(ctx, "website", noglobe.CreateKeyRequest{})

s := c.S3Settings(key, "us-east-1")
client := s3.New(s3.Options{
	BaseEndpoint: &s.Endpoint, Region: s.Region, UsePathStyle: s.UsePathStyle,
	Credentials: credentials.NewStaticCredentialsProvider(s.AccessKeyID, s.SecretAccessKey, ""),
})
```

Applications that store objects should use the AWS SDK; `S3Settings` returns what it
needs.

## Good to know

- Every call of the console API has a method. Optional arguments are pointers;
  `noglobe.Ptr` makes them.
- A refusal is a `*noglobe.Error` with `Status` and a stable `Code`;
  `noglobe.IsCode(err, "AccessDenied")` checks for one.
- Calls whose answer the API leaves open return JSON as it came.

`calls.go` is generated in the noglobe repository (`node clients/generate.mjs`).
Tests against a fresh server: `NOGLOBE_TEST_ADDRESS=... NOGLOBE_TEST_PASSWORD=... go test ./...`

## More

- [Using noglobe from applications](https://noglobe.io/docs/clients.html)
- [The management API](https://noglobe.io/docs/console-api.html) and
  [all of its calls](https://noglobe.io/docs/api-reference.html)
- [Start a server](https://noglobe.io/docs/quick-start.html) to try it

The version of the library follows its own count; it works with noglobe 0.4. The API may
still change until noglobe 1.0.

## Licence

[Apache-2.0](LICENSE). The code is written in the
[noglobe repository](https://github.com/noglobeio/noglobe/tree/main/clients); please open
issues and pull requests there.
