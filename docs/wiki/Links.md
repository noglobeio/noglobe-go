# Links

A link lets somebody open one file, or store one file, without an account and without a key. The library
calculates it with the secret key of your application and does not ask the server, so you can make as many
as you like.

- [A link to download](#a-link-to-download)
- [What a link protects, and what not](#what-a-link-protects-and-what-not)
- [Another address for people](#another-address-for-people)
- [A link to upload](#a-link-to-upload)
- [Upload from a browser](#upload-from-a-browser)
- [End a link early](#end-a-link-early)

## A link to download

```text
CreateLink(bucket, key string, expiresIn time.Duration, opts *LinkOptions) (string, error)
```

`expiresIn` is 1 second to 366 days; parts of a second are cut off. `opts` may be `nil`. Its only field is
`DownloadAs`: with it, a browser saves the file under this name. Without it, a browser shows the file if it
can, such as a PDF or an image.

This program stores a file, makes a link with a name, and opens it as a customer would, without a key:

```go
// main.go
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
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
	_, err = storage.UploadFile(context.Background(), "statements", "2026/12/customer-1842.pdf", "statement.pdf", nil)
	if err != nil {
		log.Fatal(err)
	}

	link, err := storage.CreateLink("statements", "2026/12/customer-1842.pdf", 30*day,
		&noglobe.LinkOptions{DownloadAs: "Statement December 2026.pdf"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(link)

	answer, err := http.Get(link)
	if err != nil {
		log.Fatal(err)
	}
	defer answer.Body.Close()
	fmt.Println(answer.Status)
	fmt.Println(answer.Header.Get("Content-Disposition"))
}
```

```text
https://files.example.com/statements/2026/12/customer-1842.pdf?X-Amz-Algorithm=AWS4-HMAC-SHA256&…
200 OK
attachment; filename="Statement December 2026.pdf"; filename*=UTF-8''Statement%20December%202026.pdf
```

`DownloadAs` may have letters of all languages; the browser shows them correctly.

`CreateLink` returns an error only for a wrong argument: a time outside of the limits, an empty key, a name
that cannot be a bucket. **It does not check that the file exists**, or that the key of your application may
read it. Such a link is made, but whoever opens it sees a page that says that it does not work.

The link answers `GET` only. Some programs test links with `HEAD` first; they get the status 403.

## What a link protects, and what not

- It opens exactly this file. If somebody changes anything in it, it does not work.
- **Whoever has the link can open the file**, as often as they like, also when a mail is forwarded. Send it
  only to the person whom the file is for, and choose a short time.
- The bucket, the key of the file and the name from `DownloadAs` can be read in the link. So do not use
  names of people, mail addresses or account numbers in them.
- The link carries the access key, which is only a name, and never the secret key.
- It opens the file that is there at this moment. If you replace the file, old links open the new one.
- If the file [ends](Files.md#with-an-end) before the link, the link ends with it. That is useful: 90 days
  for the file and 30 for the link means that you can send a new link for another 60 days.

For very sensitive files let people sign in to your application, and make a link for a few minutes when they
press the button. [Send a file to a customer](Send-a-file-to-a-customer.md#a-web-service) shows it.

## Another address for people

The link begins with the `Endpoint` of the client. If your application reaches the server under an internal
address, people outside cannot open that. Give the address for people as `PublicEndpoint`:

```go
// main.go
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
		Endpoint:       "http://10.0.0.5:9000",
		PublicEndpoint: "https://files.example.com",
		AccessKey:      os.Getenv("NOGLOBE_ACCESS_KEY"),
		SecretKey:      os.Getenv("NOGLOBE_SECRET_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}
	link, err := storage.CreateLink("statements", "2026/12/customer-1842.pdf", time.Hour, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(link)
}
```

```text
https://files.example.com/statements/2026/12/customer-1842.pdf?…
```

Requests go to `Endpoint`, links begin with `PublicEndpoint`. A proxy between them has to pass the `Host`
header and the path on unchanged, because the signature covers them.

## A link to upload

```text
CreateUploadLink(bucket, key string, expiresIn time.Duration) (string, error)
```

`expiresIn` is 1 second to 7 days. Whoever has the link can store the file with this key by sending the
content with `PUT`:

```go
// main.go
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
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
	link, err := storage.CreateUploadLink("statements", "inbox/form-7.txt", 10*time.Minute)
	if err != nil {
		log.Fatal(err)
	}

	// From here on it could be another program, without a key.
	request, err := http.NewRequest(http.MethodPut, link, strings.NewReader("the filled form"))
	if err != nil {
		log.Fatal(err)
	}
	request.Header.Set("Content-Type", "text/plain; charset=utf-8")
	answer, err := http.DefaultClient.Do(request)
	if err != nil {
		log.Fatal(err)
	}
	defer answer.Body.Close()
	fmt.Println(answer.Status)
}
```

```text
200 OK
```

- You choose the bucket and the key; the sender chooses the content and the `Content-Type`.
- Until it ends, the link can be used more than once. Each time it replaces the file.
- The link does not limit the size (at most 5 GiB) or the kind of the file. Look at the file before you use it.
- Such a file has no end. To delete old ones, give the bucket a
  [lifecycle rule](Administration.md#prepare-everything-for-an-application) for their folder.

## Upload from a browser

A web page can send a file directly to the storage, so that it does not go through your application. Two
things are needed.

**First, the bucket has to allow it.** A browser asks the storage whether pages of your web site may send
something there. This is called CORS. In the console open the bucket, then **Settings**, then **Access from
web pages (CORS)**: the origin of your pages, such as `https://app.example.com`, the method `PUT` and the header
`content-type`. Or once with a program, whose key needs the right `s3:PutBucketCors`:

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
	// This replaces all rules of the bucket.
	err = admin.SetBucketCors(context.Background(), "statements", noglobe.SetBucketCorsRequest{
		Rules: []noglobe.CorsRule{{
			Origins: []string{"https://app.example.com", "http://localhost:8080"},
			Methods: []string{"PUT"},
			Headers: []string{"content-type"},
			MaxAge:  noglobe.Ptr(int64(3600)), // seconds that a browser remembers it
		}},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("pages may send files now")
}
```

```text
pages may send files now
```

**Then your application gives the page a link**, and the page sends the file to it. This web server shows such
a page at <http://localhost:8080>:

```go
// main.go
package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/noglobeio/noglobe-go"
)

const page = `<!doctype html>
<title>Send a file</title>
<input type="file" id="file">
<p id="result"></p>
<script>
document.getElementById("file").onchange = async (event) => {
  const file = event.target.files[0];
  const result = document.getElementById("result");
  try {
    const link = await (await fetch("/upload-link", { method: "POST" })).text();
    const answer = await fetch(link, { method: "PUT", body: file });
    result.textContent = answer.ok ? "Sent" : "Refused: " + answer.status;
  } catch (error) {
    result.textContent = "Not sent: " + error.message;
  }
};
</script>
`

func main() {
	storage, err := noglobe.NewClient(noglobe.Config{
		Endpoint:  "https://files.example.com",
		AccessKey: os.Getenv("NOGLOBE_ACCESS_KEY"),
		SecretKey: os.Getenv("NOGLOBE_SECRET_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, page)
	})
	http.HandleFunc("POST /upload-link", func(w http.ResponseWriter, r *http.Request) {
		// In a real application: check here who asks, and whether they may send files.
		name := make([]byte, 16)
		if _, err := rand.Read(name); err != nil {
			http.Error(w, "try again later", http.StatusInternalServerError)
			return
		}
		link, err := storage.CreateUploadLink("statements", "inbox/"+hex.EncodeToString(name), 10*time.Minute)
		if err != nil {
			log.Print(err)
			http.Error(w, "try again later", http.StatusInternalServerError)
			return
		}
		fmt.Fprint(w, link)
	})
	log.Fatal(http.ListenAndServe("localhost:8080", nil))
}
```

Your application chooses the key, here a random one, so that nobody can replace the file of somebody else. The
secret key stays in your application and never goes to the browser. The browser sends the content type of the file by
itself. If the page says `Failed to fetch`, the rule
for web pages is missing or has another origin.

## End a link early

A single link cannot be ended alone. There are two ways:

- **Delete the file.** All links to it end at once.
- **Disable the access key** that made it, in the console or with
  [`Admin.SetAccessKeyStatus`](Administration.md#switch-a-key-off). All links made with this key end, for all files,
  and the application needs a new key. This is why each application should have its own.

A link also ends when the user whom the key belongs to is disabled or deleted, and when the key itself ends.

```go
// main.go
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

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
	_, err = storage.UploadFile(ctx, "statements", "2026/12/customer-1842.pdf", "statement.pdf", nil)
	if err != nil {
		log.Fatal(err)
	}
	link, err := storage.CreateLink("statements", "2026/12/customer-1842.pdf", time.Hour, nil)
	if err != nil {
		log.Fatal(err)
	}

	open := func() {
		answer, err := http.Get(link)
		if err != nil {
			log.Fatal(err)
		}
		answer.Body.Close()
		fmt.Println(answer.Status)
	}
	open()
	if err := storage.Delete(ctx, "statements", "2026/12/customer-1842.pdf"); err != nil {
		log.Fatal(err)
	}
	open()
}
```

```text
200 OK
403 Forbidden
```

The key needs the right to delete files. The status is 403 as in the example, or 404 if the key of the application may
also list the bucket; a browser shows a page that says that the link does not work any more.

Links that people make in the console with **Share** are a different kind: the server keeps a list of them and
can end each one alone. A program can make them with `Admin.CreateShareLink`, see
[all calls](Administration.md#all-calls).


## A browser upload form

`CreateUploadForm(bucket, options)` signs an HTML form that a browser can POST a
file through, straight to a bucket, without the access key ever reaching the
browser. Unlike `CreateUploadLink` (one `PUT`), the form carries a POST policy
that limits the key prefix, the size and, optionally, the content type. It does
not ask the server.

`options` is a `*UploadFormOptions`: `KeyPrefix` ends the allowed key (the key
becomes `KeyPrefix` + `${filename}`), `MaxBytes` caps the size, `ExpiresIn` is 1
second to 7 days (one hour by default), and `ContentType`, if set, is required.
The result has `URL`, the form action, and `Fields`, the hidden inputs. The
file input must come last and be named `file`:

```html
<form action="{{.URL}}" method="post" enctype="multipart/form-data">
  {{range $name, $value := .Fields}}<input type="hidden" name="{{$name}}" value="{{$value}}">
  {{end}}<input type="file" name="file">
  <button>Upload</button>
</form>
```

The server stores the file and answers `204 No Content`, or the status that a
`success_action_redirect` or `success_action_status` field asks for.
