# Errors and retries

- [Two kinds of errors](#two-kinds-of-errors)
- [The usual codes](#the-usual-codes)
- [What is tried again](#what-is-tried-again)
- [Try a stream again](#try-a-stream-again)
- [Time limits](#time-limits)

## Two kinds of errors

**The server refused the request.** The error is a `*noglobe.Error`:

| Field | Meaning |
|---|---|
| `Status` | the HTTP status, such as 404 |
| `Code` | a fixed word for your program, such as `NoSuchKey` |
| `Message` | a sentence for people; it may change |
| `RequestID` | finds the request in the log of the server. The calls of `noglobe.Admin` do not have one |

**There was no usable answer**, or the request was never sent: an ordinary Go error. It comes from the network
(`net.Error`), the context (`context.Canceled`, `context.DeadlineExceeded`), a file (`fs.ErrNotExist`), or from the
library, if an argument is wrong. The latter begin with `noglobe:`.

`errors.As` tells them apart:

```go
// main.go
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"

	"github.com/noglobeio/noglobe-go"
)

func main() {
	ctx := context.Background()
	storage, err := noglobe.NewClient(noglobe.Config{
		Endpoint:  "https://files.example.com",
		AccessKey: os.Getenv("NOGLOBE_ACCESS_KEY"),
		SecretKey: os.Getenv("NOGLOBE_SECRET_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}

	_, err = storage.Download(ctx, "statements", "2026/12/customer-9999.pdf")
	explain(err)
	_, err = storage.Download(ctx, "other-bucket", "a.txt")
	explain(err)
	_, err = storage.UploadFile(ctx, "statements", "a.pdf", "no-such-file.pdf", nil)
	explain(err)
	_, err = storage.Download(ctx, "statements", "../a.txt")
	explain(err)
}

func explain(err error) {
	var refused *noglobe.Error
	switch {
	case errors.As(err, &refused) && refused.Status == 404:
		fmt.Println("there is no such file:", refused.Code)
	case errors.As(err, &refused):
		fmt.Println("refused:", refused.Status, refused.Code, "request", refused.RequestID)
	case errors.Is(err, fs.ErrNotExist):
		fmt.Println("no file on this computer:", err)
	default:
		fmt.Println("something else:", err)
	}
}
```

```text
there is no such file: NoSuchKey
refused: 403 AccessDenied request …
no file on this computer: open no-such-file.pdf: no such file or directory
something else: noglobe: a key cannot have "." or ".." between slashes
```

An error never contains the secret key. It may contain the bucket and the key of a file.

## The usual codes

For files, from `noglobe.Client`:

| Code | Status | Cause | What to do |
|---|---|---|---|
| `NoSuchKey` | 404 | there is no such file, or it has ended | check the key; upper and lower case are different |
| `NotFound` | 404 | the same, from `GetInfo` | the server sends no more detail there |
| `NoSuchBucket` | 404 | there is no such bucket | check the name, or make it |
| `AccessDenied` | 403 | the key may not do this; it or its user is disabled; or the file does not exist and the key may not list the bucket | look at the policy of the key; try the **Policy simulator** in the console |
| `InvalidAccessKeyId` | 403 | this server does not know the access key | another server, or the key was deleted |
| `SignatureDoesNotMatch` | 403 | the secret key is wrong, or a proxy changed the `Host` header or the path | copy the key again; let the proxy pass both unchanged |
| `RequestTimeTooSkewed` | 403 | the clock of this computer is wrong by more than 15 minutes | set the clock automatically |
| `ExpiredToken` | 400 | the access key has ended | make a new one |
| `AuthorizationHeaderMalformed` | 400 | mostly another region than that of the server | set [`Region`](Configuration.md) |
| `PreconditionFailed` | 412 | `NoOverwrite`, and there is a file | that is the answer you asked for |
| `EntityTooLarge` | 400 | more than 5 GiB in one upload | use an S3 SDK, which sends parts |
| `MetadataTooLarge` | 400 | more than 2 KiB of metadata | keep it elsewhere |
| `KeyTooLongError` | 400 | the key has more than 1024 bytes | a shorter key |
| `SlowDown` | 503 | the server has too much to do | it was tried three times already; try again later, with fewer uploads at a time |
| `InsufficientStorage` | 507 | the disks are full | tell the administrator |

`ExpiredToken`, `SlowDown` and `InsufficientStorage` are described as the server documents them; the tests of this library
do not cause them.

After `GetInfo` and `Exists` the code is always one of `NotFound`, `AccessDenied` or `Unknown`, because the answer has
no text. If you want to know why something is denied, call `Download` once.

For administration, from `noglobe.Admin`, also:

| Code | Status | Cause |
|---|---|---|
| `BadRequest` | 400 | a field is wrong; the message says which |
| `BucketAlreadyOwnedByYou` | 409 | there is such a bucket already |
| `BucketNotEmpty` | 409 | only empty buckets can be deleted, without old versions |
| `NoSuchEntity` | 404 | there is no such user, group, policy or key |
| `EntityAlreadyExists` | 409 | there is one already |
| `MalformedPolicy` | 400 | the policy cannot be understood; the message says where |
| `WeakPassword` | 400 | the password is too short or too common |

If something between your program and the server answers, such as a proxy, the code may be `Unknown`. An answer
that sends you to another address (status 301, 302, 307, 308) is an error too: the library never follows it,
because the data would go somewhere else. Then the address in `Endpoint` is not the right one.

## What is tried again

The library sends a request up to three times, with a pause of about 0.2 and then 0.6 seconds, if

- no connection could be made, or it broke before the answer began,
- the server answered with the status 500, 502, 503 or 504.

It does so only where a second request does no harm:

| Call | Tried again |
|---|---|
| `Download`, `DownloadFile`, `GetInfo`, `Exists`, `List`, `Delete` | yes |
| `UploadFile`, and `Upload` with an `io.Seeker` such as `bytes.Reader`, `strings.Reader` or a file | yes |
| `Upload` with any other reader | no: it can be read only once |
| Uploads with `NoOverwrite` | no: the first attempt may have stored the file |
| `Admin`: all calls that read (`GET`) | yes |
| `Admin`: calls that change something | no |

If the connection breaks **while the content of a download is being read**, reading returns an error, and
`DownloadFile` too. These are not tried again: call them once more.

Do not build another loop around everything. For a job it is enough to note what failed and to start again later,
as in [Send a file to a customer](Send-a-file-to-a-customer.md#run-it-twice).

## Try a stream again

If you can get a stream a second time, do that in your program:

```go
// main.go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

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

	for attempt := 1; ; attempt++ {
		err := copyReport(context.Background(), storage)
		if err == nil {
			break
		}
		var refused *noglobe.Error
		if errors.As(err, &refused) && refused.Status < 500 || attempt == 3 {
			log.Fatal(err) // the same request would be refused again
		}
		time.Sleep(time.Duration(attempt) * time.Second)
	}
	fmt.Println("stored")
}

func copyReport(ctx context.Context, storage *noglobe.Client) error {
	source, err := http.Get("https://reports.example.com/2026-12.pdf")
	if err != nil {
		return err
	}
	defer source.Body.Close()
	if source.StatusCode != http.StatusOK || source.ContentLength < 0 {
		return fmt.Errorf("the source answered %s", source.Status)
	}
	_, err = storage.Upload(ctx, "statements", "reports/2026-12.pdf", source.Body, source.ContentLength, nil)
	return err
}
```

```text
stored
```

## Time limits

| | Limit |
|---|---|
| Making a connection | 10 seconds, and 10 more for HTTPS |
| A connection on which no data moves in either direction | 60 seconds |
| A whole upload or download | none |

These belong to the library's own HTTP client. With an [`HTTPClient` of yours](Configuration.md) its limits apply.

A limit for a whole call comes from the context. It includes the repeated attempts:

```go
// main.go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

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

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	err = storage.DownloadFile(ctx, "statements", "2026/12/customer-1842.pdf", "copy.pdf")
	if errors.Is(err, context.DeadlineExceeded) {
		log.Fatal("it took too long")
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("saved")
}
```

```text
saved
```

If an upload is canceled, the file is not stored. Only when the context ends in the very last moment, it can be
stored although the call returns an error.
