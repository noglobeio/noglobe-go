# Files

Everything that `noglobe.Client` does with files. For links see [Links](Links.md).

- [The program for this page](#the-program-for-this-page)
- [Upload](#upload): [from memory](#from-memory), [a file](#a-file), [a stream](#a-stream),
  [with an end](#with-an-end), [with metadata](#with-metadata), [without overwriting](#without-overwriting)
- [Describe](#describe): `GetInfo` and `Exists`
- [Download](#download)
- [List](#list)
- [Delete](#delete)
- [Names](#names)

All calls take a `context.Context` first; when it is canceled, the call ends with its error. A refusal
by the server is a `*noglobe.Error`, see [Errors and retries](Errors-and-retries.md). The errors that are
special to a call are listed with it.

## The program for this page

Each example below is a file of one program. This is its `main.go`; to try only some of them, shorten
the list. It needs any PDF with the name `statement.pdf` in the same folder.

```go
// main.go
package main

import (
	"context"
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

	examples := []func(context.Context, *noglobe.Client) error{
		uploadBytes, uploadFile, uploadStream, uploadForAYear, uploadWithMetadata, uploadOnce,
		describe, readContent, downloadFile, list, deleteFile,
	}
	for _, example := range examples {
		if err := example(context.Background(), storage); err != nil {
			log.Fatal(err)
		}
	}
}
```

The key needs these rights in the bucket: `s3:PutObject` to upload, `s3:GetObject` for `Download` and
`GetInfo`, `s3:ListBucket` for `List`, `s3:DeleteObject` for `Delete`. In the console they are the four
boxes under **Connect an application**.

## Upload

```text
Upload(ctx, bucket, key, r io.Reader, size int64, opts *UploadOptions) (*UploadResult, error)
UploadFile(ctx, bucket, key, name string, opts *UploadOptions) (*UploadResult, error)
```

`opts` may be `nil`. A file with the same key is replaced. The new file is visible only when it is
complete; until then, and if the upload fails, the old one stays. One upload is at most 5 GiB. For larger
files use an [S3 SDK](https://noglobe.io/docs/clients.html) with the same address and key.

| Field of `UploadOptions` | Meaning | If it is not given |
|---|---|---|
| `ContentType` | what kind of file it is, for browsers | from the ending of the key, see [below](#content-types) |
| `Metadata` | short texts that are stored with the file | none |
| `ExpiresIn` | the server deletes the file after this time, 60 seconds to 3650 days | the file stays |
| `NoOverwrite` | fail if there is a file with this key | the file is replaced |

| Field of `UploadResult` | Meaning |
|---|---|
| `ETag` | identifies this content, in quotes as the server sends it |
| `VersionID` | the version, if the bucket keeps versions; otherwise empty |
| `ExpiresAt` | when the server deletes the file; the zero time if never |

Errors: `NoSuchBucket`, `AccessDenied`, `PreconditionFailed` with `NoOverwrite`, `MetadataTooLarge` (2 KiB in
total), `KeyTooLongError` (1024 bytes), `InsufficientStorage`. A wrong option, or data that is longer or
shorter than its size, is an ordinary error and stores nothing.

### From memory

`bytes.NewReader` and `strings.NewReader` make a reader out of what you have:

```go
// bytes.go
package main

import (
	"bytes"
	"context"
	"fmt"

	"github.com/noglobeio/noglobe-go"
)

func uploadBytes(ctx context.Context, storage *noglobe.Client) error {
	report := []byte("month,sum\n2026-12,100\n")
	result, err := storage.Upload(ctx, "statements", "reports/2026-12.csv", bytes.NewReader(report), int64(len(report)), nil)
	if err != nil {
		return err
	}
	fmt.Println("stored with the ETag", result.ETag)
	return nil
}
```

```text
stored with the ETag "…"
```

### A file

`UploadFile` opens and closes the file and finds out its size:

```go
// file.go
package main

import (
	"context"
	"fmt"

	"github.com/noglobeio/noglobe-go"
)

func uploadFile(ctx context.Context, storage *noglobe.Client) error {
	_, err := storage.UploadFile(ctx, "statements", "2026/12/customer-1842.pdf", "statement.pdf", nil)
	if err != nil {
		return err
	}
	fmt.Println("stored statement.pdf")
	return nil
}
```

```text
stored statement.pdf
```

Folders and pipes are refused.

### A stream

Data that comes from somewhere else can go to the storage without a copy in memory. The server needs to
know its size first. Here it comes from another web server, which says it:

```go
// stream.go
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/noglobeio/noglobe-go"
)

func uploadStream(ctx context.Context, storage *noglobe.Client) error {
	source, err := http.Get("https://reports.example.com/2026-12.pdf")
	if err != nil {
		return err
	}
	defer source.Body.Close()
	if source.StatusCode != http.StatusOK {
		return errors.New(source.Status)
	}
	if source.ContentLength < 0 {
		return errors.New("the size is not known")
	}

	_, err = storage.Upload(ctx, "statements", "reports/2026-12.pdf", source.Body, source.ContentLength, nil)
	if err != nil {
		return err
	}
	fmt.Println("stored a stream")
	return nil
}
```

```text
stored a stream
```

- If the size is not known, write the data into a temporary file and use `UploadFile`.
- The reader has to end after exactly `size` bytes. Otherwise the call fails and nothing is stored.
- `Upload` does not close the reader.
- A reader that can go back (an `io.Seeker`, such as a file or a `bytes.Reader`) is read from its present
  position: once for a digest, once to send it, and again if the connection breaks. Any other reader is
  read once, so its upload is [not tried again](Errors-and-retries.md#what-is-tried-again) by itself.
- A stream that gives no data for 60 seconds ends with a timeout.

### With an end

Say how long a file is needed, and nobody has to remember to delete it. After that time it cannot be
read any more, and the server deletes it within seconds:

```go
// end.go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/noglobeio/noglobe-go"
)

func uploadForAYear(ctx context.Context, storage *noglobe.Client) error {
	result, err := storage.UploadFile(ctx, "statements", "2026/12/customer-1842.pdf", "statement.pdf",
		&noglobe.UploadOptions{ExpiresIn: 365 * 24 * time.Hour})
	if err != nil {
		return err
	}
	fmt.Println("the server deletes it on", result.ExpiresAt.Format("2 January 2006"))
	return nil
}
```

```text
the server deletes it on …
```

To change the end, upload the file again: the new file has its own end, or none. In a bucket that keeps
versions, the end belongs to this version only. More in
[the server's documentation](https://noglobe.io/docs/buckets-and-objects.html#files-that-end-by-themselves).

### With metadata

```go
// metadata.go
package main

import (
	"context"
	"fmt"

	"github.com/noglobeio/noglobe-go"
)

func uploadWithMetadata(ctx context.Context, storage *noglobe.Client) error {
	_, err := storage.UploadFile(ctx, "statements", "2026/11/customer-1842.pdf", "statement.pdf",
		&noglobe.UploadOptions{
			ContentType: "application/pdf",
			Metadata:    map[string]string{"Made-By": "billing 4.2"},
		})
	if err != nil {
		return err
	}
	info, err := storage.GetInfo(ctx, "statements", "2026/11/customer-1842.pdf")
	if err != nil {
		return err
	}
	fmt.Println(info.Metadata)
	return nil
}
```

```text
map[made-by:billing 4.2]
```

Names have letters, digits and `-`, and come back in lower case. Values have visible ASCII characters and
spaces inside; write other text encoded, for example with `url.QueryEscape`. **Whoever opens a link to the
file can see its metadata**, so do not put anything secret into it.

### Without overwriting

If two programs may store the same key, or a file must never change:

```go
// once.go
package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/noglobeio/noglobe-go"
)

func uploadOnce(ctx context.Context, storage *noglobe.Client) error {
	for range 2 {
		_, err := storage.UploadFile(ctx, "statements", "2026/10/customer-1842.pdf", "statement.pdf",
			&noglobe.UploadOptions{NoOverwrite: true})

		var refused *noglobe.Error
		switch {
		case err == nil:
			fmt.Println("stored")
		case errors.As(err, &refused) && refused.Code == "PreconditionFailed":
			fmt.Println("there is a file already")
		default:
			return err
		}
	}
	return nil
}
```

```text
stored
there is a file already
```

If several programs do this at the same time, exactly one of them stores its file. Such an upload is not
tried again by itself: if the connection breaks, the library cannot know whether the file was stored. If
you try again and get `PreconditionFailed`, it may be your own file.

### Content types

The content type tells a browser what to do with the file. The library takes it from the ending of the
key: `pdf`, `txt`, `csv`, `html`, `json`, `xml`, `zip`, `png`, `jpg`, `jpeg`, `gif`, `webp`, `svg`, `mp4`, `mp3`,
`docx` and `xlsx`. Everything else is `application/octet-stream`, which browsers save. Set `ContentType` for
other kinds.

## Describe

```text
GetInfo(ctx, bucket, key) (*Info, error)
Exists(ctx, bucket, key) (bool, error)
```

Neither of them reads the content.

```go
// describe.go
package main

import (
	"context"
	"fmt"

	"github.com/noglobeio/noglobe-go"
)

func describe(ctx context.Context, storage *noglobe.Client) error {
	info, err := storage.GetInfo(ctx, "statements", "reports/2026-12.csv")
	if err != nil {
		return err
	}
	fmt.Println(info.Size, "bytes,", info.ContentType)
	if info.ExpiresAt.IsZero() {
		fmt.Println("it stays until somebody deletes it")
	}

	found, err := storage.Exists(ctx, "statements", "reports/1999-12.csv")
	if err != nil {
		return err
	}
	fmt.Println("the report of 1999 exists:", found)
	return nil
}
```

```text
22 bytes, text/csv; charset=utf-8
it stays until somebody deletes it
the report of 1999 exists: false
```

`Info` has the fields `Size`, `ContentType`, `ETag`, `LastModified`, `VersionID`, `ExpiresAt` and `Metadata`.

If there is no file, `GetInfo` returns an error with the status 404 and the code `NotFound`, and `Exists`
returns `false`.

> **A key that may not list the bucket gets `AccessDenied` for a file that does not exist**, from
> `GetInfo`, `Exists` and `Download`. The server does not tell such a key which files there are. If your
> application asks for files that may be missing, give the key the right **List all files** too.

## Download

```text
Download(ctx, bucket, key) (io.ReadCloser, error)
DownloadFile(ctx, bucket, key, name string) error
```

`Download` returns the content as a reader. Read it to the end and close it:

```go
// read.go
package main

import (
	"context"
	"fmt"
	"io"

	"github.com/noglobeio/noglobe-go"
)

func readContent(ctx context.Context, storage *noglobe.Client) error {
	content, err := storage.Download(ctx, "statements", "reports/2026-12.csv")
	if err != nil {
		return err
	}
	defer content.Close()

	text, err := io.ReadAll(content)
	if err != nil {
		return err
	}
	fmt.Print(string(text))
	return nil
}
```

```text
month,sum
2026-12,100
```

For large files use `io.Copy` instead of `io.ReadAll`. If the connection breaks in the middle, reading
returns an error, never a short text without one; so check the error of the last read. The context
belongs to the reading too: do not cancel it before you have read everything.

`DownloadFile` stores the content in a file:

```go
// download.go
package main

import (
	"context"
	"fmt"

	"github.com/noglobeio/noglobe-go"
)

func downloadFile(ctx context.Context, storage *noglobe.Client) error {
	err := storage.DownloadFile(ctx, "statements", "2026/12/customer-1842.pdf", "copy.pdf")
	if err != nil {
		return err
	}
	fmt.Println("saved as copy.pdf")
	return nil
}
```

```text
saved as copy.pdf
```

The library writes into a temporary file next to it, `copy.pdf.….part`, and renames it at the end. So
`copy.pdf` is always complete, and an older one is replaced only then.

Errors of both: `NoSuchKey` and `NoSuchBucket` with the status 404, and `AccessDenied`.

## List

```text
List(ctx, bucket, prefix string) iter.Seq2[Object, error]
```

`List` gives every file whose key begins with `prefix`, for a `for` loop. The prefix `""` means all:

```go
// list.go
package main

import (
	"context"
	"fmt"

	"github.com/noglobeio/noglobe-go"
)

func list(ctx context.Context, storage *noglobe.Client) error {
	for file, err := range storage.List(ctx, "statements", "2026/") {
		if err != nil {
			return err
		}
		fmt.Println(file.Key)
	}
	return nil
}
```

```text
2026/10/customer-1842.pdf
2026/11/customer-1842.pdf
2026/12/customer-1842.pdf
```

- The server sends 1000 files at a time; the loop asks for more when it needs them. You can end it at any
  time with `break` or `return`.
- After an error the loop ends. Without an error the list is complete.
- The order is that of the bytes of the keys.
- `Object` has the fields `Key`, `Size`, `ETag` and `LastModified`. For more, call `GetInfo`.
- The key needs the right to list the bucket, otherwise the error is `AccessDenied`.

## Delete

```text
Delete(ctx, bucket, key) error
```

```go
// delete.go
package main

import (
	"context"
	"fmt"

	"github.com/noglobeio/noglobe-go"
)

func deleteFile(ctx context.Context, storage *noglobe.Client) error {
	if err := storage.Delete(ctx, "statements", "reports/2026-12.csv"); err != nil {
		return err
	}
	fmt.Println("deleted")
	return nil
}
```

```text
deleted
```

It is no error if there is no such file. All [links](Links.md) to the file stop working. If the bucket keeps
versions, the file is only hidden and can be [brought back](Administration.md#all-calls) with
`Admin.RestoreDeletedObject`.

To delete a whole folder with one call, there is `Admin.DeleteObjects`. It works with the key of an
application too, if this may delete files and list the bucket.

## Names

- A **bucket** has 3 to 63 lower-case letters, digits, dots and hyphens.
- A **key** is any UTF-8 text of 1 to 1024 bytes, with spaces and letters of all languages. The parts between
  slashes cannot be `.` or `..`.
- The key is a part of every link to the file, so whoever gets the link can read it. Use a number such as
  `customer-1842`, not a name, a mail address or an account number.
