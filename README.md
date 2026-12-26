# noglobe client for Go

For the management API of [noglobe](https://noglobe.io): users, policies, keys,
buckets. No dependencies; Go 1.22 or newer.

```sh
go get github.com/noglobeio/noglobe-go
```

Applications that store objects should use the AWS SDK; `S3Settings` returns what
it needs.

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

- Every call of the console API has a method. Optional arguments are pointers;
  `noglobe.Ptr` makes them.
- A refusal is a `*noglobe.Error` with `Status` and a stable `Code`;
  `noglobe.IsCode(err, "AccessDenied")` checks for one.
- Calls whose answer the API leaves open return JSON as it came.

`calls.go` is generated in the noglobe repository (`node clients/generate.mjs`).
Tests against a fresh server: `NOGLOBE_TEST_ADDRESS=... NOGLOBE_TEST_PASSWORD=... go test ./...`
