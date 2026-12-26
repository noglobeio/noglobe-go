# Getting started

At the end of this page a program of yours has stored a file, read it again and made a link to it.

- [1. A server](#1-a-server)
- [2. A bucket and a key](#2-a-bucket-and-a-key)
- [3. A new program](#3-a-new-program)
- [4. Run it](#4-run-it)
- [When it does not work](#when-it-does-not-work)

## 1. A server

If your company has a noglobe server already, ask for its address. Otherwise
[start one](https://noglobe.io/docs/quick-start.html) on your own computer. Its address is then
`http://localhost:9000`. The examples use `https://files.example.com`.

## 2. A bucket and a key

1. Open the address in a browser and sign in to the console.
2. Under **Buckets** press **Create bucket** and name it `statements`. It is private: nobody can open
   its files without a key or a link.
3. Open the bucket and press **Connect an application**. Give the application a name. Under **It may**
   leave **Store files** and **Read files and create links to them** ticked, and press **Create key**.
4. The console shows the **access key** and the **secret key**. Store both now: the secret key is
   shown only once.

This key works for this bucket only. Give each application its own, so that you can switch one off
without stopping the others.

## 3. A new program

```sh
mkdir first && cd first
go mod init first
go get github.com/noglobeio/noglobe-go
```

Put this into `main.go`, with the address of your server in `Endpoint`:

```go
// main.go
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	"github.com/noglobeio/noglobe-go"
)

func main() {
	ctx := context.Background()

	// 1. Where the server is, and with which key.
	storage, err := noglobe.NewClient(noglobe.Config{
		Endpoint:  "https://files.example.com",
		AccessKey: os.Getenv("NOGLOBE_ACCESS_KEY"),
		SecretKey: os.Getenv("NOGLOBE_SECRET_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}

	// 2. Store a text. Without ExpiresIn the file would stay until somebody deletes it.
	text := "Hello from Go"
	_, err = storage.Upload(ctx, "statements", "hello.txt", strings.NewReader(text), int64(len(text)),
		&noglobe.UploadOptions{ExpiresIn: time.Hour})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("stored")

	// 3. Read it again.
	content, err := storage.Download(ctx, "statements", "hello.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer content.Close()
	back, err := io.ReadAll(content)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("read:", string(back))

	// 4. Make a link that works for ten minutes.
	link, err := storage.CreateLink("statements", "hello.txt", 10*time.Minute, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("link:", link)
}
```

What happens in it:

1. `NewClient` checks the settings. It does not connect yet, and there is nothing to close.
2. `Upload` takes a reader and the number of bytes. When it returns without an error, the file is
   safely stored.
3. `Download` returns a reader, so that large files do not have to fit into memory. Close it.
4. `CreateLink` calculates the link. It does not ask the server.

## 4. Run it

Give the program the key in its environment, not in the code, where others would read it:

```sh
export NOGLOBE_ACCESS_KEY=NK...
export NOGLOBE_SECRET_KEY=...
```

```sh
go run .
```

It prints this. The dots stand for a text that is different each time:

```text
stored
read: Hello from Go
link: https://files.example.com/statements/hello.txt?X-Amz-Algorithm=AWS4-HMAC-SHA256&…
```

Open the link in a browser: it shows the text, without an account. In the console the file is in the
bucket `statements`. After an hour the server deletes it.

## When it does not work

| What you see | What to check |
|---|---|
| `Endpoint must be like https://files.example.com` | The address has only `http://` or `https://`, the name and, if needed, the port. No path |
| `AccessKey and SecretKey are needed` | The two variables are not set in this terminal |
| `connection refused`, `no such host`, `i/o timeout` | Is the server running, and can this computer reach it? Open the address in a browser on the same computer |
| `server gave HTTP response to HTTPS client` | The server has no certificate: the address begins with `http://` |
| `certificate signed by unknown authority` | The certificate is from your company's own authority: [Certificates](Configuration.md#certificates-of-an-own-authority) |
| `InvalidAccessKeyId` | The access key is not from this server, or it was deleted |
| `SignatureDoesNotMatch` | The secret key is wrong, often because a character was not copied. Or a proxy in front of the server changes the `Host` header |
| `AccessDenied` | The key is disabled, or may not do this in this bucket. A key from **Connect an application** works for one bucket only |
| `NoSuchBucket` | The name of the bucket is different |
| `RequestTimeTooSkewed` | The clock of this computer is wrong by more than 15 minutes |

All codes are under [Errors and retries](Errors-and-retries.md).

Next: [Send a file to a customer](Send-a-file-to-a-customer.md), or [all that you can do with files](Files.md).
