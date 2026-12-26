package noglobe

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const (
	exampleKey    = "AKIAIOSFODNN7EXAMPLE"
	exampleSecret = "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"
	vector        = "https://files.example.com/statements/2026/m%C3%BC%C5%9Ft%C9%99ri%201.pdf?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Credential=AKIAIOSFODNN7EXAMPLE%2F20260102%2Fus-east-1%2Fs3%2Faws4_request&X-Amz-Date=20260102T030405Z&X-Amz-Expires=2592000&X-Amz-SignedHeaders=host&response-content-disposition=attachment%3B%20filename%3D%22__xar__.pdf%22%3B%20filename%2A%3DUTF-8%27%27%25C3%2587%25C4%25B1xar%25C4%25B1%25C5%259F.pdf&X-Amz-Signature=2a96a70f4aaf81b8a3c3b0c5d7ccce5a92e4a89adb530f809b3f569c6b3af828"
)

var ctx = context.Background()

func example(t *testing.T, endpoint string) *Client {
	t.Helper()
	c, err := NewClient(Config{Endpoint: endpoint, AccessKey: exampleKey, SecretKey: exampleSecret})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// serve starts a server for one test and returns a client for it.
func serve(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	return example(t, s.URL)
}

func isError(err error, status int, code string) bool {
	var e *Error
	return errors.As(err, &e) && e.Status == status && e.Code == code
}

func TestVector(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	link, err := example(t, "https://files.example.com").createLink("statements", "2026/müştəri 1.pdf", 30*day, &LinkOptions{DownloadAs: "Çıxarış.pdf"}, at)
	if err != nil || link != vector {
		t.Fatalf("%v\n%s", err, link)
	}
}

func TestEndpoint(t *testing.T) {
	for _, endpoint := range []string{
		"", "files.example.com", "ftp://x", "https://", "https://x/path", "https://x?q", "https://x/?q=1", "https://x#f",
		"https://u:p@x", "https://x:99999", "https://münchen.example", "https://x y", "://",
	} {
		_, err := NewClient(Config{Endpoint: endpoint, AccessKey: "a", SecretKey: "b"})
		if err == nil {
			t.Errorf("%q is accepted", endpoint)
		} else if strings.Contains(err.Error(), "u:p") {
			t.Errorf("the error shows the password: %v", err)
		}
		if _, err := NewClient(Config{Endpoint: "https://x", AccessKey: "a", SecretKey: "b", PublicEndpoint: endpoint}); err == nil && endpoint != "" {
			t.Errorf("%q is accepted as PublicEndpoint", endpoint)
		}
	}
	for endpoint, want := range map[string]string{
		"https://Files.Example.com/": "https://files.example.com",
		"https://x:443":              "https://x",
		"http://x:80":                "http://x",
		"http://x:443":               "http://x:443",
		"http://127.0.0.1:9000":      "http://127.0.0.1:9000",
		"http://[::1]:9000":          "http://[::1]:9000",
		"http://x:":                  "http://x",
	} {
		if o, err := parseOrigin("Endpoint", endpoint); err != nil || o.String() != want {
			t.Errorf("%q: %v %v", endpoint, o, err)
		}
	}
	for _, c := range []Config{{Endpoint: "https://x", AccessKey: "a"}, {Endpoint: "https://x", SecretKey: "b"}} {
		if _, err := NewAdmin(c); err == nil {
			t.Error("a missing key is accepted")
		}
	}
}

func TestSecretIsHidden(t *testing.T) {
	config := Config{Endpoint: "https://x", AccessKey: "a", SecretKey: exampleSecret}
	client, _ := NewClient(config)
	admin, _ := NewAdmin(config)
	for _, v := range []any{config, &config, client, *client, admin, *admin, []any{client, config}} {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%d", "%q", "%x"} {
			text := fmt.Sprintf(verb, v)
			if strings.Contains(text, "EXAMPLEKEY") || strings.Contains(text, fmt.Sprintf("%x", exampleSecret)) {
				t.Errorf("%s of %T shows the secret key: %s", verb, v, text)
			}
		}
	}
}

func TestArguments(t *testing.T) {
	var calls atomic.Int32
	c := serve(t, func(http.ResponseWriter, *http.Request) { calls.Add(1) })
	link := func(d time.Duration) error { _, err := c.CreateLink("b1b", "k", d, nil); return err }
	uploadLink := func(d time.Duration) error { _, err := c.CreateUploadLink("b1b", "k", d); return err }
	info := func(bucket, key string) error { _, err := c.GetInfo(ctx, bucket, key); return err }
	upload := func(o UploadOptions) error {
		_, err := c.Upload(ctx, "b1b", "k", strings.NewReader("x"), 1, &o)
		return err
	}
	size := func(r io.Reader, size int64) error { _, err := c.Upload(ctx, "b1b", "k", r, size, nil); return err }
	for name, err := range map[string]error{
		"link of 367 days":        link(367 * day),
		"link of 0":               link(0),
		"link of half a second":   link(time.Second / 2),
		"upload link of 8 days":   uploadLink(8 * day),
		"key with ..":             info("b1b", "a/../b"),
		"key with .":              info("b1b", "./b"),
		"empty key":               info("b1b", ""),
		"key that is not UTF-8":   info("b1b", "\xff"),
		"bucket with /":           info("a/b", "k"),
		"empty bucket":            info("", "k"),
		"expiry of 5 seconds":     upload(UploadOptions{ExpiresIn: 5 * time.Second}),
		"negative expiry":         upload(UploadOptions{ExpiresIn: -time.Hour}),
		"expiry of 3651 days":     upload(UploadOptions{ExpiresIn: 3651 * day}),
		"metadata name":           upload(UploadOptions{Metadata: map[string]string{"a b": "c"}}),
		"metadata value":          upload(UploadOptions{Metadata: map[string]string{"a": "ü"}}),
		"metadata outer space":    upload(UploadOptions{Metadata: map[string]string{"a": " b"}}),
		"metadata line":           upload(UploadOptions{Metadata: map[string]string{"a": "b\nc"}}),
		"metadata twice":          upload(UploadOptions{Metadata: map[string]string{"a": "b", "A": "b"}}),
		"content type line":       upload(UploadOptions{ContentType: "a\r\nb"}),
		"negative size":           size(strings.NewReader("x"), -1),
		"no reader":               size(nil, 1),
		"bytes shorter than size": size(strings.NewReader("xy"), 3),
		"bytes longer than size":  size(strings.NewReader("xy"), 1),
		"bytes instead of none":   size(strings.NewReader("xy"), 0),
		"stream instead of none":  size(io.MultiReader(strings.NewReader("xy")), 0),
	} {
		var e *Error
		if err == nil || errors.As(err, &e) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, err := range c.List(ctx, "a/b", "") {
		if err == nil {
			t.Error("a list of a/b")
		}
	}
	admin := &Admin{c.conn}
	for _, name := range []string{"", ".", ".."} {
		if admin.DeleteUser(ctx, name) == nil {
			t.Errorf("deleted the user %q", name)
		}
	}
	for _, p := range []string{"buckets", "/a b", "/a?b=c", "/ü"} {
		if admin.Do(ctx, "GET", p, nil, nil, nil) == nil {
			t.Errorf("sent the path %q", p)
		}
	}
	if n := calls.Load(); n != 0 {
		t.Errorf("%d requests were sent", n)
	}
	if err := link(366 * day); err != nil {
		t.Error(err)
	}
}

func TestSentAsSigned(t *testing.T) {
	var got string
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		got = r.RequestURI
		if !strings.Contains(r.Header.Get("Authorization"), "SignedHeaders=host;x-amz-content-sha256;x-amz-date,") {
			t.Error(r.Header)
		}
	})
	key := "a//b/%2F+?&'()*!~ü%zz\x00:@=$,;.txt/"
	if _, err := c.GetInfo(ctx, "bbb", key); err != nil {
		t.Fatal(err)
	}
	if want := "/bbb/a//b/%252F%2B%3F%26%27%28%29%2A%21~%C3%BC%25zz%00%3A%40%3D%24%2C%3B.txt/"; got != want {
		t.Errorf("sent %s", got)
	}
	q := query{"a-b": {"1"}, "a": {"/ +*", "%"}, "Z": {""}}
	if err := (&Admin{c.conn}).Do(ctx, "GET", path("/x/%s", "a/b c%"), q, nil, nil); err != nil {
		t.Fatal(err)
	}
	if want := "/_noglobe/v1/x/a%2Fb%20c%25?Z=&a=%25&a=%2F%20%2B%2A&a-b=1"; got != want {
		t.Errorf("sent %s", got)
	}
}

func TestPublicEndpoint(t *testing.T) {
	c, err := NewClient(Config{Endpoint: "http://10.0.0.1:9000", PublicEndpoint: "https://files.example.com", AccessKey: "a", SecretKey: "b"})
	if err != nil {
		t.Fatal(err)
	}
	for _, link := range []func() (string, error){
		func() (string, error) { return c.CreateLink("bbb", "k", time.Hour, nil) },
		func() (string, error) { return c.CreateUploadLink("bbb", "k", time.Hour) },
	} {
		if l, err := link(); err != nil || !strings.HasPrefix(l, "https://files.example.com/bbb/k?") {
			t.Error(l, err)
		}
	}
}

func TestContentType(t *testing.T) {
	for key, want := range map[string]string{
		"a.PDF": "application/pdf", "a/b.tar.txt": "text/plain; charset=utf-8", "a.pdf/b": "application/octet-stream",
		"pdf": "application/octet-stream", "a.": "application/octet-stream", "a.unknown": "application/octet-stream",
	} {
		if got := typeOf(key); got != want {
			t.Errorf("%s: %s", key, got)
		}
	}
}

// stream hides that a reader could go back.
func stream(s string) io.Reader { return struct{ io.Reader }{strings.NewReader(s)} }

func TestRepeat(t *testing.T) {
	var calls atomic.Int32
	var status atomic.Int32
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.Method == "PUT" && string(body) != "hello" {
			t.Errorf("attempt %d sent %q", calls.Load(), body)
		}
		if calls.Add(1) < 3 {
			if s := int(status.Load()); s != 0 {
				w.WriteHeader(s)
			} else {
				panic(http.ErrAbortHandler) // breaks the connection
			}
		}
	})
	file := strings.NewReader("....hello")
	if _, err := file.Seek(4, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	put := func(r io.Reader, o *UploadOptions) func() error {
		return func() error {
			if s, ok := r.(*strings.Reader); ok {
				_, _ = s.Seek(-5, io.SeekEnd)
			}
			_, err := c.Upload(ctx, "bbb", "k", r, 5, o)
			return err
		}
	}
	admin := &Admin{c.conn}
	for _, x := range []struct {
		name     string
		call     func() error
		repeated bool
	}{
		{"get", func() error { _, err := c.GetInfo(ctx, "bbb", "k"); return err }, true},
		{"delete", func() error { return c.Delete(ctx, "bbb", "k") }, true},
		{"put", put(file, nil), true},
		{"put without overwriting", put(file, &UploadOptions{NoOverwrite: true}), false},
		{"put a stream", put(stream("hello"), nil), false},
		{"admin get", func() error { return admin.Do(ctx, "GET", "/x", nil, nil, nil) }, true},
		{"admin post", func() error { return admin.Do(ctx, "POST", "/x", nil, nil, nil) }, false},
		{"admin delete", func() error { return admin.Do(ctx, "DELETE", "/x", nil, nil, nil) }, false},
	} {
		for _, s := range []int32{503, 0} {
			if s == 0 && x.name == "put a stream" {
				x.call = put(stream("hello"), nil)
			}
			calls.Store(0)
			status.Store(s)
			err := x.call()
			want := int32(1)
			if x.repeated {
				want = 3
			}
			if n := calls.Load(); n != want || (err == nil) != x.repeated {
				t.Errorf("%s after %d: %d requests, %v", x.name, s, n, err)
			}
		}
	}
	calls.Store(0)
	status.Store(400)
	if err := c.Delete(ctx, "bbb", "k"); !isError(err, 400, "Unknown") || calls.Load() != 1 {
		t.Error(calls.Load(), err)
	}
}

func TestNoConnection(t *testing.T) {
	s := httptest.NewServer(http.NotFoundHandler())
	s.Close()
	c := example(t, s.URL)
	var e *Error
	if _, err := c.Exists(ctx, "bbb", "k"); err == nil || errors.As(err, &e) {
		t.Error(err)
	}
	short, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := c.Exists(short, "bbb", "k"); !errors.Is(err, context.DeadlineExceeded) || time.Since(start) > 90*time.Millisecond {
		t.Error(err, time.Since(start))
	}
}

func TestStreamLength(t *testing.T) {
	var whole atomic.Int32
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.Copy(io.Discard, r.Body); err == nil {
			whole.Add(1)
		}
	})
	large := strings.Repeat("x", 1<<20)
	for size, want := range map[int64]error{1<<20 + 1: errShort, 1<<20 - 1: errLong, 1: errLong} {
		if _, err := c.Upload(ctx, "bbb", "k", stream(large), size, nil); !errors.Is(err, want) {
			t.Errorf("size %d: %v", size, err)
		}
	}
	broken := errors.New("broken")
	if _, err := c.Upload(ctx, "bbb", "k", io.MultiReader(stream("a"), brokenReader{broken}), 5, nil); !errors.Is(err, broken) {
		t.Error(err)
	}
	time.Sleep(50 * time.Millisecond)
	if n := whole.Load(); n != 0 {
		t.Errorf("%d wrong uploads were complete", n)
	}
	if _, err := c.Upload(ctx, "bbb", "k", stream(large), 1<<20, nil); err != nil || whole.Load() != 1 {
		t.Error(whole.Load(), err)
	}
}

type brokenReader struct{ err error }

func (r brokenReader) Read([]byte) (int, error) { return 0, r.err }

// A pipe is a file that cannot seek.
func TestPipe(t *testing.T) {
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if body, _ := io.ReadAll(r.Body); string(body) != "hello" || r.Header.Get("X-Amz-Content-Sha256") != unsigned {
			t.Error(string(body), r.Header)
		}
	})
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	go func() { _, _ = w.WriteString("hello"); w.Close() }()
	if _, err := c.Upload(ctx, "bbb", "k", r, 5, nil); err != nil {
		t.Error(err)
	}
}

// Canceling must not wait for a stream that has nothing to give.
func TestCancel(t *testing.T) {
	c := serve(t, func(w http.ResponseWriter, r *http.Request) { _, _ = io.Copy(io.Discard, r.Body) })
	r, w := io.Pipe()
	defer w.Close()
	short, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := c.Upload(short, "bbb", "k", r, 5, nil); done <- err }()
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Error(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("still waiting")
	}
}

// slowReader gives a byte at a time.
type slowReader struct {
	io.Reader
	pause time.Duration
}

func (r slowReader) Read(p []byte) (int, error) {
	time.Sleep(r.pause)
	return r.Reader.Read(p[:1])
}

// A connection may not be silent for long, but a transfer may take longer.
func TestSilence(t *testing.T) {
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		if r.Method == "PUT" {
			return
		}
		w.(http.Flusher).Flush()
		if r.URL.Path == "/bbb/silent" {
			<-r.Context().Done()
		}
		for range 8 {
			time.Sleep(100 * time.Millisecond)
			_, _ = io.WriteString(w, "x")
			w.(http.Flusher).Flush()
		}
	})
	c.conn.http.Transport = newTransport(300 * time.Millisecond)
	// 5000 bytes are more than net/http collects before it writes.
	parts := []io.Reader{}
	for range 8 {
		parts = append(parts, slowReader{strings.NewReader("x"), 100 * time.Millisecond}, stream(strings.Repeat("x", 4999)))
	}
	if _, err := c.Upload(ctx, "bbb", "k", io.MultiReader(parts...), 40000, nil); err != nil {
		t.Error(err)
	}
	read := func(key string) (string, error) {
		r, err := c.Download(ctx, "bbb", key)
		if err != nil {
			return "", err
		}
		defer r.Close()
		b, err := io.ReadAll(r)
		return string(b), err
	}
	if s, err := read("slow"); s != "xxxxxxxx" || err != nil {
		t.Error(s, err)
	}
	if _, err := read("silent"); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Error(err)
	}
}

// The reason of a refusal is not lost if it comes before the end of the body.
func TestEarlyRefusal(t *testing.T) {
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		_ = http.NewResponseController(w).EnableFullDuplex()
		w.WriteHeader(403)
		_, _ = io.WriteString(w, "<Error><Code>QuotaExceeded</Code></Error>")
		_ = http.NewResponseController(w).Flush()
		time.Sleep(20 * time.Millisecond)
	})
	large := strings.Repeat("x", 20<<20)
	for name, r := range map[string]io.Reader{"bytes": strings.NewReader(large), "stream": stream(large)} {
		if _, err := c.Upload(ctx, "bbb", "k", r, int64(len(large)), nil); !isError(err, 403, "QuotaExceeded") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Several spaces are sent as they are, but signed as one.
func TestSpacesInSignature(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	s := newSigner(exampleKey, exampleSecret, "us-east-1")
	signed := func(value string) string {
		r := httptest.NewRequest("PUT", "https://files.example.com/bbb/k", nil)
		r.Header.Set("X-Amz-Meta-A", value)
		s.authorize(r, "/bbb/k", "", emptyHash, at)
		if r.Header.Get("X-Amz-Meta-A") != value {
			t.Errorf("%q was changed", value)
		}
		return r.Header.Get("Authorization")
	}
	if signed("a   b  c") != signed("a b c") || signed("a b") == signed("ab") {
		t.Error("the signatures are wrong")
	}
}

func TestRedirectIsNotFollowed(t *testing.T) {
	var calls atomic.Int32
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		http.Redirect(w, r, "/elsewhere", http.StatusTemporaryRedirect)
	})
	if _, err := c.Download(ctx, "bbb", "k"); !isError(err, 307, "Unknown") || calls.Load() != 1 {
		t.Error(calls.Load(), err)
	}
	own := &http.Client{}
	c, err := NewClient(Config{Endpoint: c.conn.origin.String(), AccessKey: "a", SecretKey: "b", HTTPClient: own})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Download(ctx, "bbb", "k"); !isError(err, 307, "Unknown") || calls.Load() != 2 {
		t.Error(calls.Load(), err)
	}
	if own.CheckRedirect != nil {
		t.Error("the caller's http.Client was changed")
	}
}

func TestPrivateAuthority(t *testing.T) {
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	s.Config.ErrorLog = log.New(io.Discard, "", 0)
	s.StartTLS()
	defer s.Close()
	var unknown *tls.CertificateVerificationError
	if _, err := example(t, s.URL).Exists(ctx, "bbb", "k"); !errors.As(err, &unknown) {
		t.Error(err)
	}
	c, err := NewClient(Config{Endpoint: s.URL, AccessKey: "a", SecretKey: "b", HTTPClient: s.Client()})
	if err != nil {
		t.Fatal(err)
	}
	if found, err := c.Exists(ctx, "bbb", "k"); err != nil || !found {
		t.Error(found, err)
	}
}

func TestErrors(t *testing.T) {
	for _, x := range []struct {
		method, body  string
		status        int
		code, message string
	}{
		{"GET", `<?xml version="1.0"?><Error xmlns="x"><Code>NoSuchKey</Code><Message>a &lt;b&gt; &#252;</Message></Error>`, 404, "NoSuchKey", "a <b> ü"},
		{"GET", `{"error":"Conflict","message":"not empty"}`, 409, "Conflict", "not empty"},
		{"GET", `<html><p>Bad`, 418, "Unknown", "I'm a teapot"},
		{"GET", ``, 412, "PreconditionFailed", "Precondition Failed"},
		{"GET", ``, 599, "Unknown", "status 599"},
		{"HEAD", ``, 404, "NotFound", "Not Found"},
		{"HEAD", ``, 403, "AccessDenied", "Forbidden"},
	} {
		c := serve(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Amz-Request-Id", "id1")
			w.WriteHeader(x.status)
			_, _ = io.WriteString(w, x.body)
		})
		_, err := c.object(ctx, x.method, "bbb", "k")
		var e *Error
		if !errors.As(err, &e) || *e != (Error{x.status, x.code, x.message, "id1"}) {
			t.Errorf("%+v: %+v", x, err)
		}
	}
}

func TestPartialDownload(t *testing.T) {
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "10")
		_, _ = io.WriteString(w, "12345")
	})
	dir := t.TempDir()
	name := filepath.Join(dir, "file")
	if err := os.WriteFile(name, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := c.DownloadFile(ctx, "bbb", "k", name); err == nil {
		t.Error("a partial download succeeded")
	}
	if b, _ := os.ReadFile(name); string(b) != "old" {
		t.Errorf("the file holds %q", b)
	}
	if files, _ := os.ReadDir(dir); len(files) != 1 {
		t.Error(files)
	}
	r, err := c.Download(ctx, "bbb", "k")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, err := io.ReadAll(r); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Error(err)
	}
}

// What is stored in gzip comes as it is stored.
func TestStoredEncoding(t *testing.T) {
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept-Encoding") != "identity" {
			t.Error(r.Header)
		}
		w.Header().Set("Content-Encoding", "gzip")
		_, _ = io.WriteString(w, "\x1f\x8bnot really")
	})
	r, err := c.Download(ctx, "bbb", "k")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if b, err := io.ReadAll(r); err != nil || !bytes.HasPrefix(b, []byte("\x1f\x8b")) {
		t.Error(b, err)
	}
}

func TestListPages(t *testing.T) {
	var mu sync.Mutex
	var asked []string
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked = append(asked, r.URL.RawQuery)
		mu.Unlock()
		switch r.URL.Query().Get("continuation-token") {
		case "":
			_, _ = io.WriteString(w, `<ListBucketResult><IsTruncated>true</IsTruncated><NextContinuationToken>a+/=</NextContinuationToken><Contents><Key>a+b%2F%C3%BC</Key><Size>3</Size><ETag>&quot;e&quot;</ETag><LastModified>2026-01-02T03:04:05.000Z</LastModified></Contents></ListBucketResult>`)
		case "a+/=":
			_, _ = io.WriteString(w, `<ListBucketResult><IsTruncated>true</IsTruncated><Contents><Key>c</Key></Contents></ListBucketResult>`)
		}
	})
	var got []Object
	var last error
	for o, err := range c.List(ctx, "bbb", "p/") {
		if last = err; err == nil {
			got = append(got, o)
		}
	}
	first := Object{"a b/ü", 3, `"e"`, time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	if len(got) != 1 || got[0] != first {
		t.Error(got)
	}
	if last == nil {
		t.Error("a list without its end succeeded")
	}
	want := []string{"encoding-type=url&list-type=2&max-keys=1000&prefix=p%2F", "continuation-token=a%2B%2F%3D&encoding-type=url&list-type=2&max-keys=1000&prefix=p%2F"}
	if strings.Join(asked, " ") != strings.Join(want, " ") {
		t.Error(asked)
	}
	for range c.List(ctx, "bbb", "p/") {
		break
	}
	if len(asked) != 3 {
		t.Error("the list went on after break")
	}
}
