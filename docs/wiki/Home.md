# noglobe for Go

noglobe is open-source object storage that runs on your own servers. It keeps files in **buckets**;
each file has a name in its bucket, the **key**, such as `2026/12/customer-1842.pdf`. A slash in a
key is shown as a folder.

This library is for programs in Go that use such a server. It does two things:

| Type | For |
|---|---|
| `noglobe.Client` | applications: store files, read them, and make links that people can open without an account |
| `noglobe.Admin` | administration: buckets, users, access keys, policies, the cluster |

A program does not sign in. It has an **access key**, which has two parts: the access key itself, which
is a name, and the secret key, which is like a password. The library signs each request with it.

## What it needs

- Go 1.23 or newer. The library uses the standard library only.
- A noglobe server, version 0.5 or newer. [Start one](https://noglobe.io/docs/quick-start.html) on
  your own computer in two minutes.

## The shortest useful program

It stores a file for 90 days and prints a link that works for 30:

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

	link, err := storage.CreateLink("statements", "2026/12/customer-1842.pdf", 30*day, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(link)
}
```

[Getting started](Getting-started.md) shows how to get the key and run it.

## The pages

| Page | What it answers |
|---|---|
| [Getting started](Getting-started.md) | Install the library, make a bucket and a key, run the first program |
| [Send a file to a customer](Send-a-file-to-a-customer.md) | The whole case: a job that mails statements, and a web service that receives PDFs |
| [Files](Files.md) | Upload, download, describe, list and delete, with all options |
| [Links](Links.md) | Links to download and to upload, also from a browser, and how to end them |
| [Administration](Administration.md) | Buckets, users, keys and policies from a program, and all calls |
| [Errors and retries](Errors-and-retries.md) | What can go wrong, what to do, what is tried again by itself |
| [Configuration](Configuration.md) | All settings, own certificates, proxies, goroutines, testing your application |
| [Upgrading from 0.4](Upgrading-from-0.4.md) | Why there is no login any more, and the new names |

The server has [its own documentation](https://noglobe.io/docs/). The comments in the code are at
[pkg.go.dev](https://pkg.go.dev/github.com/noglobeio/noglobe-go).

To correct a page, change it in the [noglobe repository](https://github.com/noglobeio/noglobe), folder
`clients/go/docs/wiki`.
