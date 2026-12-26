# Configuration

- [All settings](#all-settings)
- [One client for the whole program](#one-client-for-the-whole-program)
- [Certificates of an own authority](#certificates-of-an-own-authority)
- [Proxies](#proxies)
- [Test your application](#test-your-application)

## All settings

`NewClient` and `NewAdmin` take the same `noglobe.Config`:

| Field | Meaning | If it is not given |
|---|---|---|
| `Endpoint` | the address of the server: `https://`, the name, and the port if it is not 443. For `Admin` the address of the console; on a single server both are the same | an error |
| `AccessKey` | the name of the key | an error |
| `SecretKey` | the secret part of the key | an error |
| `Region` | the region that the server is configured with | `us-east-1`, as on the server |
| `PublicEndpoint` | the address in [links](Links.md#another-address-for-people), if people reach the server under another one. `Admin` does not use it | the `Endpoint` |
| `HTTPClient` | an `*http.Client` of yours, for own certificates, a proxy or other limits | one with the [time limits](Errors-and-retries.md#time-limits) of the library |

Both functions check the settings and return an error if one cannot be right. They do not connect, so a wrong key
shows only at the first call.

The library reads no files and no environment variables for its settings, apart from those for a
[proxy](#proxies). Read the keys from the environment or from where you keep your secrets, and never put them into
the code. Printing a `Config`, a `Client` or an `Admin` does not show the secret key; encoding a `Config` as JSON does.

About an `HTTPClient` of yours:

- Leave its `Timeout` at 0. It would cut off large files in the middle.
- The library uses a copy that never follows redirects. Yours is not changed.
- The time limits are then those of your client, as in the examples below.

## One client for the whole program

Make one client when the program starts, and use it everywhere. It may be used by many goroutines at the same time.
There is nothing to close. This program stores ten files, four at a time:

```go
// main.go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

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

	keys := make(chan string)
	var workers sync.WaitGroup
	for range 4 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for key := range keys {
				_, err := storage.Upload(context.Background(), "statements", key, strings.NewReader(key), int64(len(key)), nil)
				if err != nil {
					log.Printf("%s: %v", key, err)
				}
			}
		}()
	}
	for i := range 10 {
		keys <- fmt.Sprintf("notes/%d.txt", i)
	}
	close(keys)
	workers.Wait()
	fmt.Println("done")
}
```

```text
done
```

## Certificates of an own authority

The library trusts what the operating system trusts. If your company signs its certificates itself, the best way is to
install the certificate of its authority on the computer. If that is not possible, give it to the client:

```go
// main.go
package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/noglobeio/noglobe-go"
)

func main() {
	client, err := clientFor("/etc/ssl/company-ca.pem")
	if err != nil {
		log.Fatal(err)
	}
	storage, err := noglobe.NewClient(noglobe.Config{
		Endpoint:   "https://files.example.com",
		AccessKey:  os.Getenv("NOGLOBE_ACCESS_KEY"),
		SecretKey:  os.Getenv("NOGLOBE_SECRET_KEY"),
		HTTPClient: client,
	})
	if err != nil {
		log.Fatal(err)
	}
	found, err := storage.Exists(context.Background(), "statements", "2026/12/customer-1842.pdf")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("connected; the file exists:", found)
}

// clientFor trusts the authorities of the system and those in a PEM file.
func clientFor(file string) (*http.Client, error) {
	pem, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	roots, err := x509.SystemCertPool()
	if err != nil {
		return nil, err
	}
	if !roots.AppendCertsFromPEM(pem) {
		return nil, errors.New("there is no certificate in " + file)
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{RootCAs: roots}
	transport.ResponseHeaderTimeout = time.Minute
	return &http.Client{Transport: transport}, nil
}
```

```text
connected; the file exists: false
```

Do not switch the check off with `InsecureSkipVerify`: anybody in between could then read the files.

## Proxies

If the environment variables `HTTPS_PROXY`, `HTTP_PROXY` and `NO_PROXY` are set, the library uses them, as other Go
programs do. Requests to `localhost` never go through a proxy. To name a proxy in the program:

```go
// main.go
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/noglobeio/noglobe-go"
)

func main() {
	proxy, err := url.Parse("http://proxy.example.com:3128")
	if err != nil {
		log.Fatal(err)
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = http.ProxyURL(proxy)
	transport.ResponseHeaderTimeout = time.Minute

	storage, err := noglobe.NewClient(noglobe.Config{
		Endpoint:   "https://files.example.com",
		AccessKey:  os.Getenv("NOGLOBE_ACCESS_KEY"),
		SecretKey:  os.Getenv("NOGLOBE_SECRET_KEY"),
		HTTPClient: &http.Client{Transport: transport},
	})
	if err != nil {
		log.Fatal(err)
	}
	found, err := storage.Exists(context.Background(), "statements", "2026/12/customer-1842.pdf")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("connected; the file exists:", found)
}
```

```text
connected; the file exists: false
```

A proxy that stands in front of the server has to pass the `Host` header and the path on unchanged, because the
signature covers them.

## Test your application

**Without a server**, let your code depend on a small interface with only the calls that it uses. `*noglobe.Client` fits
it, and so does a replacement in your tests:

```go
// statement.go
package statement

import (
	"bytes"
	"context"
	"io"
	"time"

	"github.com/noglobeio/noglobe-go"
)

// Storage is what this package needs. *noglobe.Client has it.
type Storage interface {
	Upload(ctx context.Context, bucket, key string, r io.Reader, size int64, opts *noglobe.UploadOptions) (*noglobe.UploadResult, error)
	CreateLink(bucket, key string, expiresIn time.Duration, opts *noglobe.LinkOptions) (string, error)
}

// Publish stores a statement and returns the link for the customer.
func Publish(ctx context.Context, s Storage, key string, pdf []byte) (string, error) {
	_, err := s.Upload(ctx, "statements", key, bytes.NewReader(pdf), int64(len(pdf)),
		&noglobe.UploadOptions{ExpiresIn: 90 * 24 * time.Hour})
	if err != nil {
		return "", err
	}
	return s.CreateLink("statements", key, 30*24*time.Hour, nil)
}
```

```go
// statement_test.go
package statement

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/noglobeio/noglobe-go"
)

var _ Storage = (*noglobe.Client)(nil)

// memory keeps files in a map, or fails.
type memory struct {
	files map[string][]byte
	err   error
}

func (m *memory) Upload(_ context.Context, bucket, key string, r io.Reader, _ int64, _ *noglobe.UploadOptions) (*noglobe.UploadResult, error) {
	if m.err != nil {
		return nil, m.err
	}
	content, err := io.ReadAll(r)
	m.files[bucket+"/"+key] = content
	return &noglobe.UploadResult{}, err
}

func (m *memory) CreateLink(bucket, key string, _ time.Duration, _ *noglobe.LinkOptions) (string, error) {
	return "https://storage.test/" + bucket + "/" + key, nil
}

func TestPublish(t *testing.T) {
	m := &memory{files: map[string][]byte{}}
	link, err := Publish(context.Background(), m, "a.pdf", []byte("%PDF"))
	if err != nil || link != "https://storage.test/statements/a.pdf" || string(m.files["statements/a.pdf"]) != "%PDF" {
		t.Error(link, err, m.files)
	}
}

func TestPublishFails(t *testing.T) {
	full := &noglobe.Error{Status: 507, Code: "InsufficientStorage"}
	if _, err := Publish(context.Background(), &memory{err: full}, "a.pdf", nil); !errors.Is(err, full) {
		t.Error(err)
	}
}
```

```sh
go test .
```

**With a server**, [start one](https://noglobe.io/docs/quick-start.html) for the tests, make a bucket and a key for them, and
read both from the environment. Skip these tests if the variables are not set, so that `go test` works everywhere. Use
a different prefix for each run, and an end of an hour for the files, so that nothing stays behind.

`CreateLink` needs no server at all: a client with an invented address and key makes a link of the right form.
