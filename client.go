package noglobe

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"iter"
	"net/http"
	"net/url"
	"os"
	pathpkg "path"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const day = 24 * time.Hour

// Client stores files and makes links to them. Make one with [NewClient]. It is
// safe for concurrent use.
type Client struct {
	conn     *connection
	public   origin // in links
	pageSize int
}

// NewClient checks the configuration; it does not connect.
func NewClient(config Config) (*Client, error) {
	conn, err := newConnection(config)
	if err != nil {
		return nil, err
	}
	public := conn.origin
	if config.PublicEndpoint != "" {
		if public, err = parseOrigin("PublicEndpoint", config.PublicEndpoint); err != nil {
			return nil, err
		}
	}
	return &Client{conn: conn, public: public, pageSize: 1000}, nil
}

// String describes the client without its secret key.
func (c *Client) String() string { return fmt.Sprintf("noglobe.Client(%v)", c.conn) }

// GoString is the same as String.
func (c *Client) GoString() string { return c.String() }

// UploadOptions are the options of [Client.Upload] and [Client.UploadFile].
type UploadOptions struct {
	// ContentType comes from the ending of the key if it is empty.
	ContentType string

	// Metadata has names of letters, digits and -, and values of visible ASCII
	// and inner spaces. The names come back in lower case.
	Metadata map[string]string

	// ExpiresIn is when the server deletes the file: after 60 seconds to 3650
	// days. 0 keeps it.
	ExpiresIn time.Duration

	// NoOverwrite makes the upload fail with the code "PreconditionFailed" if
	// there is a file already. Such an upload is not repeated by itself.
	NoOverwrite bool
}

// UploadResult is what the server says about a stored file.
type UploadResult struct {
	ETag      string    // with its quotes
	VersionID string    // empty if the bucket has no versions
	ExpiresAt time.Time // zero if the file does not expire
}

// Info describes a file.
type Info struct {
	Size         int64
	ContentType  string
	ETag         string // with its quotes
	LastModified time.Time
	VersionID    string            // empty if the bucket has no versions
	ExpiresAt    time.Time         // zero if the file does not expire
	Metadata     map[string]string // the names are in lower case
}

// Object is an entry of a list.
type Object struct {
	Key          string
	Size         int64
	ETag         string // with its quotes
	LastModified time.Time
}

// LinkOptions are the options of [Client.CreateLink].
type LinkOptions struct {
	// DownloadAs makes the browser save the file under this name instead of
	// showing it.
	DownloadAs string
}

// Upload stores what r holds, which must be exactly size bytes and at most 5
// GiB. opts may be nil.
//
// If r is an [io.Seeker], such as a file or a [bytes.Reader], it is read from
// its position once for a digest and once to send it, and again if the
// connection breaks. Any other reader is read and sent once. Upload does not
// close r.
func (c *Client) Upload(ctx context.Context, bucket, key string, r io.Reader, size int64, opts *UploadOptions) (*UploadResult, error) {
	path, err := objectPath(bucket, key)
	if err != nil {
		return nil, err
	}
	if opts == nil {
		opts = &UploadOptions{}
	}
	header, err := uploadHeader(key, opts)
	if err != nil {
		return nil, err
	}
	a, err := c.conn.send(ctx, request{
		method: http.MethodPut, path: path, header: header, body: r, size: size, repeat: !opts.NoOverwrite,
	})
	if err != nil {
		return nil, err
	}
	discard(a)
	return &UploadResult{
		ETag:      a.Header.Get("Etag"),
		VersionID: a.Header.Get("X-Amz-Version-Id"),
		ExpiresAt: expiresAt(a.Header),
	}, nil
}

// UploadFile stores the file at name. opts may be nil.
func (c *Client) UploadFile(ctx context.Context, bucket, key, name string, opts *UploadOptions) (*UploadResult, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	s, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !s.Mode().IsRegular() {
		return nil, fmt.Errorf("noglobe: %s is not a regular file", name)
	}
	return c.Upload(ctx, bucket, key, f, s.Size(), opts)
}

// Download returns the content of a file. The caller closes it. Reading ends
// with [io.ErrUnexpectedEOF] or another error if the connection breaks, never
// with [io.EOF].
func (c *Client) Download(ctx context.Context, bucket, key string) (io.ReadCloser, error) {
	a, err := c.object(ctx, http.MethodGet, bucket, key)
	if err != nil {
		return nil, err
	}
	return a.Body, nil
}

// DownloadFile stores the content of a file at name. The file appears there, or
// replaces an older one, only when it is complete.
func (c *Client) DownloadFile(ctx context.Context, bucket, key, name string) (err error) {
	a, err := c.object(ctx, http.MethodGet, bucket, key)
	if err != nil {
		return err
	}
	defer a.Body.Close()

	random := make([]byte, 8)
	if _, err := rand.Read(random); err != nil {
		return err
	}
	part := name + "." + hex.EncodeToString(random) + ".part"
	f, err := os.OpenFile(part, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			f.Close() // does nothing if it is closed
			os.Remove(part)
		}
	}()
	n, err := io.Copy(f, a.Body)
	if err != nil {
		return err
	}
	if n != a.ContentLength {
		return errors.New("noglobe: the download is not complete")
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(part, name)
}

// GetInfo describes a file without its content.
func (c *Client) GetInfo(ctx context.Context, bucket, key string) (*Info, error) {
	a, err := c.object(ctx, http.MethodHead, bucket, key)
	if err != nil {
		return nil, err
	}
	discard(a)
	modified, _ := http.ParseTime(a.Header.Get("Last-Modified"))
	info := &Info{
		Size:         a.ContentLength,
		ContentType:  a.Header.Get("Content-Type"),
		ETag:         a.Header.Get("Etag"),
		LastModified: modified,
		VersionID:    a.Header.Get("X-Amz-Version-Id"),
		ExpiresAt:    expiresAt(a.Header),
		Metadata:     map[string]string{},
	}
	for name, values := range a.Header {
		if name, ok := strings.CutPrefix(strings.ToLower(name), "x-amz-meta-"); ok {
			info.Metadata[name] = strings.Join(values, ",")
		}
	}
	return info, nil
}

// Exists tells whether there is a file. Every failure except the status 404 is
// an error.
func (c *Client) Exists(ctx context.Context, bucket, key string) (bool, error) {
	a, err := c.object(ctx, http.MethodHead, bucket, key)
	if err != nil {
		var e *Error
		if errors.As(err, &e) && e.Status == http.StatusNotFound {
			return false, nil
		}
		return false, err
	}
	discard(a)
	return true, nil
}

// Delete deletes a file. It also succeeds if there is none.
func (c *Client) Delete(ctx context.Context, bucket, key string) error {
	a, err := c.object(ctx, http.MethodDelete, bucket, key)
	if err != nil {
		return err
	}
	discard(a)
	return nil
}

// List returns every file whose key begins with prefix, in the order of the
// keys. It asks for one page after another while the loop runs. The loop ends
// after an error.
func (c *Client) List(ctx context.Context, bucket, prefix string) iter.Seq2[Object, error] {
	return func(yield func(Object, error) bool) {
		token := ""
		for {
			p, err := c.page(ctx, bucket, prefix, token)
			if err != nil {
				yield(Object{}, err)
				return
			}
			for _, o := range p.Contents {
				if !yield(o, nil) {
					return
				}
			}
			if !p.IsTruncated {
				return
			}
			token = p.NextContinuationToken
		}
	}
}

type page struct {
	Contents              []Object
	IsTruncated           bool
	NextContinuationToken string
}

func (c *Client) page(ctx context.Context, bucket, prefix, token string) (*page, error) {
	if err := checkBucket(bucket); err != nil {
		return nil, err
	}
	q := query{"encoding-type": {"url"}, "list-type": {"2"}, "prefix": {prefix}}
	q.set("max-keys", c.pageSize)
	if token != "" {
		q.set("continuation-token", token)
	}
	a, err := c.conn.send(ctx, request{method: http.MethodGet, path: "/" + bucket, query: q, repeat: true})
	if err != nil {
		return nil, err
	}
	defer a.Body.Close()
	p := new(page)
	if err := xml.NewDecoder(a.Body).Decode(p); err != nil {
		return nil, fmt.Errorf("noglobe: reading the list: %w", err)
	}
	if p.IsTruncated && p.NextContinuationToken == "" {
		return nil, errors.New("noglobe: the list is not complete, but the server does not say how it goes on")
	}
	for i := range p.Contents {
		o := &p.Contents[i]
		if o.Key, err = url.QueryUnescape(o.Key); err != nil {
			return nil, fmt.Errorf("noglobe: reading the list: %w", err)
		}
	}
	return p, nil
}

// CreateLink returns a link that anybody who has it can open until it ends, in
// 1 second to 366 days. It does not ask the server. opts may be nil.
func (c *Client) CreateLink(bucket, key string, expiresIn time.Duration, opts *LinkOptions) (string, error) {
	return c.createLink(bucket, key, expiresIn, opts, time.Now())
}

func (c *Client) createLink(bucket, key string, expiresIn time.Duration, opts *LinkOptions, now time.Time) (string, error) {
	q := query{}
	if opts != nil && opts.DownloadAs != "" {
		if !utf8.ValidString(opts.DownloadAs) {
			return "", errors.New("noglobe: DownloadAs is not UTF-8")
		}
		q.set("response-content-disposition", fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`,
			notPlain.ReplaceAllString(opts.DownloadAs, "_"), encode(opts.DownloadAs)))
	}
	return c.link(http.MethodGet, bucket, key, expiresIn, 366*day, q, now)
}

// CreateUploadLink returns a link that takes one PUT with the content of a file
// until it ends, in 1 second to 7 days. It does not ask the server.
func (c *Client) CreateUploadLink(bucket, key string, expiresIn time.Duration) (string, error) {
	return c.link(http.MethodPut, bucket, key, expiresIn, 7*day, nil, time.Now())
}

// UploadFormOptions shapes a browser upload form. A zero value is valid.
type UploadFormOptions struct {
	KeyPrefix   string        // the allowed key prefix; ${filename} is appended
	MaxBytes    int64         // largest upload in bytes, or 0 for no limit
	ExpiresIn   time.Duration // 1 second to 7 days, or 0 for one hour
	ContentType string        // if set, the required Content-Type
}

// UploadForm is a signed HTML form for a browser to POST a file straight to a
// bucket. Render URL as the form action with method=post and
// enctype=multipart/form-data, Fields as hidden inputs, and
// <input type=file name=file> last.
type UploadForm struct {
	URL    string            `json:"url"`
	Fields map[string]string `json:"fields"`
}

// CreateUploadForm signs a browser upload form without asking the server. The
// access key never reaches the browser.
func (c *Client) CreateUploadForm(bucket string, opts *UploadFormOptions) (*UploadForm, error) {
	return c.createUploadForm(bucket, opts, time.Now())
}

func (c *Client) createUploadForm(bucket string, opts *UploadFormOptions, now time.Time) (*UploadForm, error) {
	if !bucketName.MatchString(bucket) {
		return nil, errors.New("noglobe: this is not a bucket name")
	}
	var o UploadFormOptions
	if opts != nil {
		o = *opts
	}
	expiresIn := o.ExpiresIn
	if expiresIn == 0 {
		expiresIn = time.Hour
	}
	if expiresIn < time.Second || expiresIn > 7*day {
		return nil, errors.New("noglobe: ExpiresIn must be 1 second to 7 days")
	}
	if o.MaxBytes < 0 {
		return nil, errors.New("noglobe: MaxBytes cannot be negative")
	}
	s := c.conn.signer
	date := now.UTC().Format(dateForm)
	expiration := now.Add(expiresIn).UTC().Format("2006-01-02T15:04:05Z")
	credential := s.accessKey + "/" + s.scope(date)
	cond := []any{
		map[string]string{"bucket": bucket},
		[]any{"starts-with", "$key", o.KeyPrefix},
	}
	if o.MaxBytes > 0 {
		cond = append(cond, []any{"content-length-range", 0, o.MaxBytes})
	}
	if o.ContentType != "" {
		cond = append(cond, map[string]string{"Content-Type": o.ContentType})
	}
	raw, err := json.Marshal(struct {
		Expiration string `json:"expiration"`
		Conditions []any  `json:"conditions"`
	}{expiration, cond})
	if err != nil {
		return nil, err
	}
	policy := base64.StdEncoding.EncodeToString(raw)
	fields := map[string]string{
		"key":              o.KeyPrefix + "${filename}",
		"x-amz-algorithm":  algorithm,
		"x-amz-credential": credential,
		"x-amz-date":       date,
		"policy":           policy,
		"x-amz-signature":  s.signPolicy(date, policy),
	}
	if o.ContentType != "" {
		fields["Content-Type"] = o.ContentType
	}
	return &UploadForm{URL: c.public.String() + "/" + bucket, Fields: fields}, nil
}

func (c *Client) link(method, bucket, key string, expiresIn, most time.Duration, q query, now time.Time) (string, error) {
	path, err := objectPath(bucket, key)
	if err != nil {
		return "", err
	}
	if expiresIn < time.Second || expiresIn > most {
		return "", fmt.Errorf("noglobe: a link must end in 1 second to %d days", most/day)
	}
	return c.conn.signer.link(c.public, method, path, expiresIn, q, now), nil
}

// object sends a request without a body for one file.
func (c *Client) object(ctx context.Context, method, bucket, key string) (*http.Response, error) {
	path, err := objectPath(bucket, key)
	if err != nil {
		return nil, err
	}
	return c.conn.send(ctx, request{method: method, path: path, repeat: true})
}

var (
	bucketName    = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]+$`)
	metadataName  = regexp.MustCompile(`^[A-Za-z0-9-]+$`)
	metadataValue = regexp.MustCompile(`^([!-~]([ -~]*[!-~])?)?$`)
	notPlain      = regexp.MustCompile(`[^A-Za-z0-9 ._-]`)
)

func checkBucket(bucket string) error {
	if !bucketName.MatchString(bucket) {
		return fmt.Errorf("noglobe: %q is not a bucket name", bucket)
	}
	return nil
}

// objectPath returns the encoded path of a file.
func objectPath(bucket, key string) (string, error) {
	if err := checkBucket(bucket); err != nil {
		return "", err
	}
	if key == "" {
		return "", errors.New("noglobe: the key is empty")
	}
	if !utf8.ValidString(key) {
		return "", errors.New("noglobe: the key is not UTF-8")
	}
	parts := strings.Split(key, "/")
	for i, part := range parts {
		if part == "." || part == ".." {
			return "", errors.New(`noglobe: a key cannot have "." or ".." between slashes`)
		}
		parts[i] = encode(part)
	}
	return "/" + bucket + "/" + strings.Join(parts, "/"), nil
}

func uploadHeader(key string, opts *UploadOptions) (http.Header, error) {
	h := http.Header{}
	contentType := opts.ContentType
	if contentType == "" {
		contentType = typeOf(key)
	}
	if !metadataValue.MatchString(contentType) {
		return nil, errors.New("noglobe: ContentType is not plain ASCII text")
	}
	h.Set("Content-Type", contentType)
	for name, value := range opts.Metadata {
		if !metadataName.MatchString(name) {
			return nil, fmt.Errorf("noglobe: metadata: %q is not a name of letters, digits and -", name)
		}
		if !metadataValue.MatchString(value) {
			return nil, fmt.Errorf("noglobe: metadata: the value of %q is not plain ASCII text", name)
		}
		name = "X-Amz-Meta-" + name
		if h.Values(name) != nil {
			return nil, errors.New("noglobe: metadata: two names differ only in upper and lower case")
		}
		h.Set(name, value)
	}
	if opts.ExpiresIn != 0 {
		if opts.ExpiresIn < time.Minute || opts.ExpiresIn > 3650*day {
			return nil, errors.New("noglobe: ExpiresIn must be 60 seconds to 3650 days")
		}
		h.Set("X-Noglobe-Expires-In", wholeSeconds(opts.ExpiresIn))
	}
	if opts.NoOverwrite {
		h.Set("If-None-Match", "*")
	}
	return h, nil
}

var types = map[string]string{
	".pdf":  "application/pdf",
	".txt":  "text/plain; charset=utf-8",
	".csv":  "text/csv; charset=utf-8",
	".html": "text/html; charset=utf-8",
	".json": "application/json",
	".xml":  "application/xml",
	".zip":  "application/zip",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".svg":  "image/svg+xml",
	".mp4":  "video/mp4",
	".mp3":  "audio/mpeg",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
}

// typeOf is the same on every computer, unlike mime.TypeByExtension.
func typeOf(key string) string {
	if t := types[strings.ToLower(pathpkg.Ext(key))]; t != "" {
		return t
	}
	return "application/octet-stream"
}

func expiresAt(h http.Header) time.Time {
	unix, err := strconv.ParseInt(h.Get("X-Noglobe-Expires-At"), 10, 64)
	if err != nil || unix == 0 {
		return time.Time{}
	}
	return time.Unix(unix, 0)
}

// discard reads the little that is left of an answer, so that its connection
// can be used again.
func discard(a *http.Response) {
	_, _ = io.Copy(io.Discard, io.LimitReader(a.Body, 1<<16))
	a.Body.Close()
}
