# noglobe for Go

[noglobe](https://noglobe.io) is open-source object storage for your own servers, with an
S3-compatible API and a web console. With this library an application stores files, gives
people links to them that end by themselves, and administers the storage.

Go 1.23 or newer. No dependencies.

```sh
go get github.com/noglobeio/noglobe-go
```

## Send a file to a customer

Store a statement for 90 days and mail a link that works for 30:

```go
import "github.com/noglobeio/noglobe-go"

const day = 24 * time.Hour

storage, err := noglobe.NewClient(noglobe.Config{
	Endpoint:  "https://files.example.com",
	AccessKey: os.Getenv("NOGLOBE_ACCESS_KEY"),
	SecretKey: os.Getenv("NOGLOBE_SECRET_KEY"),
})
if err != nil {
	return err
}

_, err = storage.Upload(ctx, "statements", "2026/12/customer-1842.pdf", bytes.NewReader(pdf), int64(len(pdf)),
	&noglobe.UploadOptions{ExpiresIn: 90 * day})
if err != nil {
	return err
}

link, err := storage.CreateLink("statements", "2026/12/customer-1842.pdf", 30*day,
	&noglobe.LinkOptions{DownloadAs: "Statement December 2026.pdf"})
// Put the link into the mail. It opens without an account or a password.
```

Files are private: only this link opens this one file, as often as the customer likes. After
30 days the link ends, after 90 days the server deletes the file. Whoever has the link can open
it, so send it only to the customer; to end it earlier, delete the file or disable the key.

Create the key in the console under **Access keys**, with a policy that allows only what the
application does:

```json
{ "Version": "2012-10-17",
  "Statement": [{ "Effect": "Allow", "Action": ["s3:PutObject", "s3:GetObject"], "Resource": "arn:aws:s3:::statements/*" }] }
```

## Files

Errors are left out here to keep it short:

```go
_, err = storage.UploadFile(ctx, "photos", "cat.jpg", "/tmp/cat.jpg", nil)
err = storage.DownloadFile(ctx, "photos", "cat.jpg", "/tmp/copy.jpg")

content, err := storage.Download(ctx, "notes", "todo.txt") // an io.ReadCloser
defer content.Close()
text, err := io.ReadAll(content)

info, err := storage.GetInfo(ctx, "notes", "todo.txt")
fmt.Println(info.Size, info.ExpiresAt)

if found, err := storage.Exists(ctx, "notes", "old.txt"); err == nil && found {
	err = storage.Delete(ctx, "notes", "old.txt")
}

for file, err := range storage.List(ctx, "photos", "2026/") {
	if err != nil {
		return err
	}
	fmt.Println(file.Key, file.Size)
}

// A browser can send a file directly: fetch(address, { method: "PUT", body: file })
address, err := storage.CreateUploadLink("photos", "from-browser.jpg", 10*time.Minute)
```

`Upload` takes an `io.Reader` and its size. `UploadOptions` has `ContentType`, `Metadata`,
`ExpiresIn` and `NoOverwrite`; `nil` means none of them. One upload is at most 5 GiB; for
larger files use an S3 SDK with the same address and key.

## Administration

```go
admin, err := noglobe.NewAdmin(noglobe.Config{
	Endpoint: "https://console.example.com", AccessKey: accessKey, SecretKey: secretKey,
})

err = admin.CreateBucket(ctx, noglobe.CreateBucketRequest{Name: "statements"})
err = admin.CreateUser(ctx, noglobe.CreateUserRequest{Name: "billing", Policies: []string{"ReadOnly"}})
key, err := admin.CreateAccessKey(ctx, "billing", noglobe.CreateAccessKeyRequest{
	Description: noglobe.Ptr("billing job"),
})
fmt.Println(key.AccessKeyID) // key.SecretKey is shown only this once
```

Names in the path come first, everything else in one struct. Optional fields are pointers;
`noglobe.Ptr` makes them. For users, keys, policies and the cluster the access key needs a
policy of its own that allows the `iam:` or `admin:` actions.

## Good to know

- There is nothing to open or close: each request is signed with the access key. Keep the
  secret key on the server, never in a web page. One client can be used by many goroutines.
- If the server refuses a request, the error is a `*noglobe.Error` with `Status`, a stable
  `Code` such as `NoSuchKey` or `AccessDenied`, and a `RequestID` to find it in the server's log:

  ```go
  var refused *noglobe.Error
  if errors.As(err, &refused) && refused.Code == "NoSuchKey" {
  	// there is no such file
  }
  ```

- Broken connections and overloaded servers are tried again, up to three times. An upload is
  tried again only if its reader is an `io.Seeker`, such as a file or a `bytes.Reader`.
- If people reach the storage under another address than the application, give it as
  `PublicEndpoint`: it is used in links.
- Certificates that the system trusts are trusted. For those of a private authority, give an
  own `http.Client`:

  ```go
  roots, err := x509.SystemCertPool()
  if err != nil {
  	return err
  }
  pem, err := os.ReadFile("/etc/ssl/company-ca.pem")
  if err != nil {
  	return err
  }
  if !roots.AppendCertsFromPEM(pem) {
  	return errors.New("no certificate in company-ca.pem")
  }
  transport := http.DefaultTransport.(*http.Transport).Clone()
  transport.TLSClientConfig = &tls.Config{RootCAs: roots}

  storage, err := noglobe.NewClient(noglobe.Config{
  	Endpoint: "https://files.example.com", AccessKey: accessKey, SecretKey: secretKey,
  	HTTPClient: &http.Client{Transport: transport},
  })
  ```

## More

- [Using noglobe from applications](https://noglobe.io/docs/clients.html)
- [All calls of the management API](https://noglobe.io/docs/api-reference.html)
- [Start a server](https://noglobe.io/docs/quick-start.html) to try it

Version 0.5 of the library needs noglobe 0.5. The API may still change until noglobe 1.0.

## Licence

[Apache-2.0](https://github.com/noglobeio/noglobe-go/blob/main/LICENSE). The code is written in the
[noglobe repository](https://github.com/noglobeio/noglobe/tree/main/clients); please open
issues and pull requests there.
