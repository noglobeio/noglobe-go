# noglobe for Go

[![Go Reference](https://pkg.go.dev/badge/github.com/noglobeio/noglobe-go.svg)](https://pkg.go.dev/github.com/noglobeio/noglobe-go)
[![Version](https://img.shields.io/github/v/tag/noglobeio/noglobe-go?label=version)](https://github.com/noglobeio/noglobe-go/tags)
[![Licence](https://img.shields.io/badge/licence-Apache--2.0-blue)](https://github.com/noglobeio/noglobe-go/blob/main/LICENSE)

[noglobe](https://noglobe.io) is open-source object storage for your own servers, with an S3-compatible API and a
web console. With this library a Go program stores files there, gives people links to them that end by themselves, and
administers the storage.

- [Install](#install)
- [Send a file to a customer](#send-a-file-to-a-customer)
- [The key and what it may do](#the-key-and-what-it-may-do)
- [Files](#files), [Links](#links), [Administration](#administration)
- [Errors](#errors), [Configuration](#configuration), [Versions](#versions)
- [Documentation](#documentation)

## Install

```sh
go get github.com/noglobeio/noglobe-go
```

It needs Go 1.23 or newer and nothing else, and a noglobe server:
[start one](https://noglobe.io/docs/quick-start.html) on your own computer in two minutes.

## Send a file to a customer

A company makes a PDF for a customer and mails a link to it. The customer opens it without an account. The link works
for 30 days, and the server deletes the file after 90:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/noglobeio/noglobe-go"
)

const day = 24 * time.Hour

func main() {
	storage, err := noglobe.NewClient(noglobe.Config{
		Endpoint:  "https://files.example.com",
		AccessKey: os.Getenv("NOGLOBE_ACCESS_KEY"),
		SecretKey: os.Getenv("NOGLOBE_SECRET_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}

	_, err = storage.UploadFile(context.Background(), "statements", "2026/12/customer-1842.pdf", "statement.pdf",
		&noglobe.UploadOptions{ExpiresIn: 90 * day})
	if err != nil {
		log.Fatal(err)
	}

	link, err := storage.CreateLink("statements", "2026/12/customer-1842.pdf", 30*day,
		&noglobe.LinkOptions{DownloadAs: "Statement December 2026.pdf"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(link) // put it into the mail
}
```

The bucket stays private, and the link opens only this file. **Whoever has the link can open it**, as often as they
like, so send it only to the customer. To end it earlier, delete the file. The name of the file can be read in the
link: use a number, not the name of a person.

The whole case, with the PDF, the mail, a web service and a job that can run twice:
[Send a file to a customer](https://github.com/noglobeio/noglobe-go/blob/main/docs/wiki/Send-a-file-to-a-customer.md).

## The key and what it may do

A program does not sign in. It has an access key, and the library signs each request with it. In the console open the
bucket and press **Connect an application**: this makes a key that works for this bucket only. Its policy looks like
this, with one line for each thing that you allow:

```json
{ "Version": "2012-10-17",
  "Statement": [
    { "Effect": "Allow", "Action": ["s3:PutObject", "s3:GetObject", "s3:DeleteObject"], "Resource": "arn:aws:s3:::statements/*" },
    { "Effect": "Allow", "Action": "s3:ListBucket", "Resource": "arn:aws:s3:::statements" }] }
```

The program above needs only `s3:PutObject` and `s3:GetObject`. Give each application its own key, and pass it in the
environment, not in the code.

## Files

```go
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/noglobeio/noglobe-go"
)

func main() {
	storage, err := noglobe.NewClient(noglobe.Config{
		Endpoint:  "https://files.example.com",
		AccessKey: os.Getenv("NOGLOBE_ACCESS_KEY"),
		SecretKey: os.Getenv("NOGLOBE_SECRET_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := files(context.Background(), storage); err != nil {
		log.Fatal(err)
	}
}

func files(ctx context.Context, storage *noglobe.Client) error {
	// Store what is in memory: a reader and its size.
	text := "call Anna"
	_, err := storage.Upload(ctx, "statements", "notes/todo.txt", strings.NewReader(text), int64(len(text)), nil)
	if err != nil {
		return err
	}

	// Read it again.
	content, err := storage.Download(ctx, "statements", "notes/todo.txt")
	if err != nil {
		return err
	}
	defer content.Close()
	back, err := io.ReadAll(content)
	if err != nil {
		return err
	}
	fmt.Println(string(back))

	// List what is there, and delete it.
	for file, err := range storage.List(ctx, "statements", "notes/") {
		if err != nil {
			return err
		}
		fmt.Println(file.Key, file.Size)
		if err := storage.Delete(ctx, "statements", file.Key); err != nil {
			return err
		}
	}
	return nil
}
```

```text
call Anna
notes/todo.txt 9
```

All methods of `noglobe.Client`:

| Method | Does |
|---|---|
| `Upload(ctx, bucket, key, reader, size, options)` | stores what a reader gives, at most 5 GiB |
| `UploadFile(ctx, bucket, key, name, options)` | stores a file |
| `Download(ctx, bucket, key)` | returns the content as an `io.ReadCloser` |
| `DownloadFile(ctx, bucket, key, name)` | saves the content in a file, which appears only when it is complete |
| `GetInfo(ctx, bucket, key)` | size, content type, dates, end and metadata |
| `Exists(ctx, bucket, key)` | true or false; needs the right to list the bucket |
| `Delete(ctx, bucket, key)` | deletes a file; no error if there is none |
| `List(ctx, bucket, prefix)` | all files whose key begins with the prefix, for a `for` loop |
| `CreateLink(bucket, key, expiresIn, options)` | a link to open the file, for up to 366 days |
| `CreateUploadLink(bucket, key, expiresIn)` | a link to store the file with `PUT`, for up to 7 days |
| `CreateUploadForm(bucket, options)` | a signed HTML form for a browser to POST a file, with a size and prefix limit |

`UploadOptions` has `ContentType`, `Metadata`, `ExpiresIn` and `NoOverwrite`; `LinkOptions` has `DownloadAs`. Both may
be `nil`. Each with an example: [Files](https://github.com/noglobeio/noglobe-go/blob/main/docs/wiki/Files.md).

## Links

`CreateLink` and `CreateUploadLink` calculate a link without asking the server. With an upload link, a browser can send a
file directly to the storage: `fetch(link, { method: "PUT", body: file })`.

```go
package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/noglobeio/noglobe-go"
)

func main() {
	storage, err := noglobe.NewClient(noglobe.Config{
		Endpoint:       "http://10.0.0.5:9000",      // how this program reaches the server
		PublicEndpoint: "https://files.example.com", // how people reach it
		AccessKey:      os.Getenv("NOGLOBE_ACCESS_KEY"),
		SecretKey:      os.Getenv("NOGLOBE_SECRET_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}
	link, err := storage.CreateUploadLink("statements", "inbox/form-7.pdf", 10*time.Minute)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(link)
}
```

```text
https://files.example.com/statements/inbox/form-7.pdf?…
```

The rule that the bucket needs for browsers, a complete page, and how to end links early:
[Links](https://github.com/noglobeio/noglobe-go/blob/main/docs/wiki/Links.md).

## Administration

`noglobe.Admin` makes buckets, users, keys and policies, and looks after the cluster:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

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
	if err := admin.CreateBucket(ctx, noglobe.CreateBucketRequest{Name: "statements"}); err != nil {
		log.Fatal(err)
	}
	err = admin.CreateUser(ctx, noglobe.CreateUserRequest{Name: "billing", Policies: []string{"ReadWrite"}})
	if err != nil {
		log.Fatal(err)
	}
	key, err := admin.CreateAccessKey(ctx, "billing", noglobe.CreateAccessKeyRequest{
		Description: noglobe.Ptr("billing job"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(key.AccessKeyID, key.SecretKey) // the secret key is shown only here
}
```

```text
NK… …
```

For users, keys, policies and the cluster, the access key needs a policy of its own that names rights beginning with
`iam:` or `admin:`. How to make one, and a table of all calls:
[Administration](https://github.com/noglobeio/noglobe-go/blob/main/docs/wiki/Administration.md).

## Errors

If the server refuses a request, the error is a `*noglobe.Error` with `Status`, a fixed `Code` such as `NoSuchKey`, a
`Message` and a `RequestID` for the log of the server:

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/noglobeio/noglobe-go"
)

func main() {
	storage, err := noglobe.NewClient(noglobe.Config{
		Endpoint:  "https://files.example.com",
		AccessKey: os.Getenv("NOGLOBE_ACCESS_KEY"),
		SecretKey: os.Getenv("NOGLOBE_SECRET_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}
	err = storage.DownloadFile(context.Background(), "statements", "2026/12/customer-9999.pdf", "copy.pdf")
	var refused *noglobe.Error
	if errors.As(err, &refused) && refused.Code == "NoSuchKey" {
		fmt.Println("there is no such statement")
	} else if err != nil {
		log.Fatal(err)
	}
}
```

```text
there is no such statement
```

Broken connections and an overloaded server are tried again, up to three times, where a second request does no harm.
All codes with their causes:
[Errors and retries](https://github.com/noglobeio/noglobe-go/blob/main/docs/wiki/Errors-and-retries.md).

## Configuration

| Field of `noglobe.Config` | Meaning |
|---|---|
| `Endpoint`, `AccessKey`, `SecretKey` | the address of the server and the two parts of the key |
| `Region` | `us-east-1` if it is not given |
| `PublicEndpoint` | the address in links, if people use another one than your program |
| `HTTPClient` | an `*http.Client` of yours, for a proxy or certificates of an own authority |

Make one client for the whole program; many goroutines can use it, and there is nothing to close. Certificates, proxies
and how to test your application:
[Configuration](https://github.com/noglobeio/noglobe-go/blob/main/docs/wiki/Configuration.md).

## Versions

Version 0.5 of the library needs Go 1.23 or newer and a noglobe server 0.5 or newer. It was tested with Go 1.23 and
1.27 on macOS, and with a server 0.5. The API may still change until noglobe 1.0. Coming from 0.4, where a program
signed in with a password: [Upgrading](https://github.com/noglobeio/noglobe-go/blob/main/docs/wiki/Upgrading-from-0.4.md).

## Documentation

- [Overview](https://github.com/noglobeio/noglobe-go/blob/main/docs/wiki/Home.md)
- [Getting started](https://github.com/noglobeio/noglobe-go/blob/main/docs/wiki/Getting-started.md)
- [Send a file to a customer](https://github.com/noglobeio/noglobe-go/blob/main/docs/wiki/Send-a-file-to-a-customer.md)
- [Files](https://github.com/noglobeio/noglobe-go/blob/main/docs/wiki/Files.md)
- [Links](https://github.com/noglobeio/noglobe-go/blob/main/docs/wiki/Links.md)
- [Administration](https://github.com/noglobeio/noglobe-go/blob/main/docs/wiki/Administration.md)
- [Errors and retries](https://github.com/noglobeio/noglobe-go/blob/main/docs/wiki/Errors-and-retries.md)
- [Configuration](https://github.com/noglobeio/noglobe-go/blob/main/docs/wiki/Configuration.md)
- [Upgrading from 0.4](https://github.com/noglobeio/noglobe-go/blob/main/docs/wiki/Upgrading-from-0.4.md)

About the server: [noglobe.io/docs](https://noglobe.io/docs/).

## Contribute

This library is written in the [noglobe repository](https://github.com/noglobeio/noglobe), folder
[`clients/go`](https://github.com/noglobeio/noglobe/tree/main/clients/go), and copied here for each release. Please open
issues and pull requests there. `go test ./...` runs without a server; with one:
`node clients/test-server.mjs -- go test ./...`. `calls.go` is generated by `node clients/generate.mjs`.

## Licence

[Apache-2.0](https://github.com/noglobeio/noglobe-go/blob/main/LICENSE)
