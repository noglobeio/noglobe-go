package noglobe

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// serverConfig is for a fresh server, which clients/test-server.mjs starts:
//
//	node ../test-server.mjs -- go test ./...
func serverConfig(t *testing.T) Config {
	t.Helper()
	c := Config{
		Endpoint:  os.Getenv("NOGLOBE_ENDPOINT"),
		AccessKey: os.Getenv("NOGLOBE_ACCESS_KEY"),
		SecretKey: os.Getenv("NOGLOBE_SECRET_KEY"),
	}
	if c.Endpoint == "" {
		t.Skip("NOGLOBE_ENDPOINT is not set")
	}
	return c
}

func must[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

// fixture is a bucket of its own for a test.
type fixture struct {
	*testing.T
	config Config
	client *Client
	admin  *Admin
	bucket string
}

func newFixture(t *testing.T, bucket string) *fixture {
	config := serverConfig(t)
	f := &fixture{t, config, must[*Client](t)(NewClient(config)), must[*Admin](t)(NewAdmin(config)), bucket}
	f.ok(f.admin.CreateBucket(ctx, CreateBucketRequest{Name: bucket}))
	t.Cleanup(func() {
		for more := true; more; {
			r := must[*DeleteObjectsResult](t)(f.admin.DeleteObjects(ctx, bucket, DeleteObjectsRequest{Prefix: Ptr("many/")}))
			more = r.More
		}
		for o, err := range f.client.List(ctx, bucket, "") {
			f.ok(err)
			f.ok(f.client.Delete(ctx, bucket, o.Key))
		}
		f.ok(f.admin.DeleteBucket(ctx, bucket))
		if _, err := f.admin.GetBucket(ctx, bucket); !hasStatus(err, 404) {
			t.Error(err)
		}
	})
	return f
}

func (f *fixture) ok(err error) {
	f.Helper()
	if err != nil {
		f.Fatal(err)
	}
}

func (f *fixture) upload(key, text string, opts *UploadOptions) *UploadResult {
	f.Helper()
	return must[*UploadResult](f.T)(f.client.Upload(ctx, f.bucket, key, strings.NewReader(text), int64(len(text)), opts))
}

func (f *fixture) text(c *Client, key string) string {
	f.Helper()
	r := must[io.ReadCloser](f.T)(c.Download(ctx, f.bucket, key))
	defer r.Close()
	return string(must[[]byte](f.T)(io.ReadAll(r)))
}

func hasStatus(err error, status int) bool {
	var e *Error
	return errors.As(err, &e) && e.Status == status
}

const oddKey = "a b/ü+?&%'()*!~.txt"

func TestUploadForm(t *testing.T) {
	f := newFixture(t, "go-form-test")
	form, err := f.client.CreateUploadForm(f.bucket, &UploadFormOptions{KeyPrefix: "forms/", MaxBytes: 1 << 20, ContentType: "text/plain"})
	f.ok(err)
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	for k, v := range form.Fields {
		f.ok(w.WriteField(k, v))
	}
	fw := must[io.Writer](t)(w.CreateFormFile("file", "note.txt"))
	must[int](t)(fw.Write([]byte("go browser upload")))
	f.ok(w.Close())
	resp := must[*http.Response](t)(http.Post(form.URL, w.FormDataContentType(), &body))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("status %d: %s", resp.StatusCode, b)
	}
	if got := f.text(f.client, "forms/note.txt"); got != "go browser upload" {
		t.Fatalf("got %q", got)
	}
}

func TestFiles(t *testing.T) {
	f := newFixture(t, "go-files")
	c := f.client

	up := f.upload(oddKey, "hello", &UploadOptions{Metadata: map[string]string{"Owner": "a b", "Two": "a  b", "Empty": ""}})
	if up.ETag == "" || !up.ExpiresAt.IsZero() {
		t.Error(up)
	}
	if s := f.text(c, oddKey); s != "hello" {
		t.Error(s)
	}
	info := must[*Info](t)(c.GetInfo(ctx, f.bucket, oddKey))
	if info.Size != 5 || info.ContentType != "text/plain; charset=utf-8" || info.ETag != up.ETag ||
		info.Metadata["owner"] != "a b" || info.Metadata["two"] != "a  b" || time.Since(info.LastModified).Abs() > time.Minute {
		t.Errorf("%+v", info)
	}

	_, err := c.Upload(ctx, f.bucket, oddKey, strings.NewReader("again"), 5, &UploadOptions{NoOverwrite: true})
	if !isError(err, 412, "PreconditionFailed") {
		t.Error(err)
	}
	f.upload("new", "x", &UploadOptions{NoOverwrite: true, ContentType: "x/y"})
	if i := must[*Info](t)(c.GetInfo(ctx, f.bucket, "new")); i.ContentType != "x/y" {
		t.Error(i)
	}

	f.upload("empty", "", nil)
	must[*UploadResult](t)(c.Upload(ctx, f.bucket, "nothing", nil, 0, nil))
	for _, key := range []string{"empty", "nothing"} {
		if i := must[*Info](t)(c.GetInfo(ctx, f.bucket, key)); i.Size != 0 {
			t.Error(i)
		}
		if s := f.text(c, key); s != "" {
			t.Error(s)
		}
	}

	large := strings.Repeat("7", 3<<20)
	must[*UploadResult](t)(c.Upload(ctx, f.bucket, "stream", stream(large), int64(len(large)), nil))
	if f.text(c, "stream") != large {
		t.Error("the stream came back different")
	}
	for _, size := range []int64{1, 3} {
		if _, err := c.Upload(ctx, f.bucket, "x", stream("xy"), size, nil); err == nil {
			t.Errorf("2 bytes were stored as %d", size)
		}
	}
	if must[bool](t)(c.Exists(ctx, f.bucket, "x")) || !must[bool](t)(c.Exists(ctx, f.bucket, oddKey)) {
		t.Error("exists")
	}
	if must[bool](t)(c.Exists(ctx, "no-such-bucket-1", "x")) {
		t.Error("exists in no bucket")
	}
	_, err = c.Download(ctx, f.bucket, "none")
	var e *Error
	if !errors.As(err, &e) || e.Status != 404 || e.Code != "NoSuchKey" || e.RequestID == "" {
		t.Errorf("%+v", err)
	}

	dir := t.TempDir()
	in, out := filepath.Join(dir, "in.pdf"), filepath.Join(dir, "out.pdf")
	f.ok(os.WriteFile(in, []byte(large), 0o600))
	must[*UploadResult](t)(c.UploadFile(ctx, f.bucket, "in.pdf", in, nil))
	f.ok(c.DownloadFile(ctx, f.bucket, "in.pdf", out))
	if b := must[[]byte](t)(os.ReadFile(out)); !bytes.Equal(b, []byte(large)) {
		t.Error("the file came back different")
	}
	if err := c.DownloadFile(ctx, f.bucket, "none", filepath.Join(dir, "none")); !hasStatus(err, 404) {
		t.Error(err)
	}
	if files := must[[]os.DirEntry](t)(os.ReadDir(dir)); len(files) != 2 {
		t.Error(files)
	}
	if _, err := c.UploadFile(ctx, f.bucket, "x", dir, nil); err == nil {
		t.Error("stored a folder")
	}

	f.ok(c.Delete(ctx, f.bucket, oddKey))
	f.ok(c.Delete(ctx, f.bucket, oddKey))
	if must[bool](t)(c.Exists(ctx, f.bucket, oddKey)) {
		t.Error("still there after Delete")
	}
}

func fetch(t *testing.T, method, address, body string) (*http.Response, string) {
	t.Helper()
	r := must[*http.Request](t)(http.NewRequest(method, address, strings.NewReader(body)))
	a := must[*http.Response](t)(http.DefaultClient.Do(r))
	defer a.Body.Close()
	return a, string(must[[]byte](t)(io.ReadAll(a.Body)))
}

func TestExpiryAndLinks(t *testing.T) {
	f := newFixture(t, "go-links")
	c := f.client

	up := f.upload("statement.pdf", "%PDF-1.7", &UploadOptions{ExpiresIn: 90 * day})
	if (time.Until(up.ExpiresAt) - 90*day).Abs() > time.Minute {
		t.Error(up.ExpiresAt)
	}
	if i := must[*Info](t)(c.GetInfo(ctx, f.bucket, "statement.pdf")); !i.ExpiresAt.Equal(up.ExpiresAt) {
		t.Error(i.ExpiresAt, up.ExpiresAt)
	}

	link := must[string](t)(c.CreateLink(f.bucket, "statement.pdf", 60*day, &LinkOptions{DownloadAs: "Çıxarış.pdf"}))
	a, text := fetch(t, "GET", link, "")
	if a.StatusCode != 200 || a.Header.Get("Content-Type") != "application/pdf" || text != "%PDF-1.7" {
		t.Error(a.Status, a.Header, text)
	}
	if d := a.Header.Get("Content-Disposition"); !strings.HasPrefix(d, `attachment; filename="__xar__.pdf"; filename*=UTF-8''%C3%87`) {
		t.Error(d)
	}
	f.upload(oddKey, "odd", nil)
	if _, text := fetch(t, "GET", must[string](t)(c.CreateLink(f.bucket, oddKey, time.Minute, nil)), ""); text != "odd" {
		t.Error(text)
	}
	put := must[string](t)(c.CreateUploadLink(f.bucket, "from-browser.txt", time.Minute))
	if a, text := fetch(t, "PUT", put, "sent"); a.StatusCode != 200 {
		t.Error(a.Status, text)
	}
	if s := f.text(c, "from-browser.txt"); s != "sent" {
		t.Error(s)
	}

	config := f.config
	config.SecretKey = "wrong"
	wrong := must[*Client](t)(NewClient(config))
	if _, err := wrong.GetInfo(ctx, f.bucket, oddKey); !isError(err, 403, "AccessDenied") {
		t.Error(err)
	}
	if _, err := wrong.Exists(ctx, f.bucket, oddKey); !hasStatus(err, 403) {
		t.Error(err)
	}
	if _, err := wrong.Download(ctx, f.bucket, oddKey); !isError(err, 403, "SignatureDoesNotMatch") {
		t.Error(err)
	}
	if a, _ := fetch(t, "GET", must[string](t)(wrong.CreateLink(f.bucket, oddKey, time.Minute, nil)), ""); a.StatusCode != 403 {
		t.Error(a.Status)
	}
}

func TestLongList(t *testing.T) {
	f := newFixture(t, "go-list")
	const count = 1001
	keys := make(chan string)
	var workers sync.WaitGroup
	for range 32 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for key := range keys {
				if _, err := f.client.Upload(ctx, f.bucket, key, nil, 0, nil); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	for i := range count {
		keys <- fmt.Sprintf("many/ü %d", i)
	}
	close(keys)
	workers.Wait()
	f.upload("other", "x", nil)

	seen := map[string]bool{}
	for o, err := range f.client.List(ctx, f.bucket, "many/") {
		f.ok(err)
		if seen[o.Key] || o.ETag == "" || o.LastModified.IsZero() {
			t.Errorf("%+v", o)
		}
		seen[o.Key] = true
	}
	if len(seen) != count || !seen["many/ü 1000"] {
		t.Error(len(seen))
	}
	for _, err := range f.client.List(ctx, "no-such-bucket-1", "") {
		if !isError(err, 404, "NoSuchBucket") {
			t.Error(err)
		}
	}
}

func policy(action, resource string) string {
	return fmt.Sprintf(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":%q,"Resource":%q}]}`, action, resource)
}

func TestAdministration(t *testing.T) {
	f := newFixture(t, "go-admin")
	a := f.admin
	f.upload("file", "sent", nil)

	f.ok(a.SetPolicy(ctx, SetPolicyRequest{Name: "read-go", Document: policy("s3:GetObject", "arn:aws:s3:::go-admin/*")}))
	f.ok(a.CreateUser(ctx, CreateUserRequest{Name: "robot", Policies: []string{"read-go"}}))
	f.ok(a.CreateGroup(ctx, CreateGroupRequest{Name: "team"}))
	f.ok(a.AddGroupMember(ctx, "team", AddGroupMemberRequest{User: "robot"}))
	if g := must[*Group](t)(a.GetGroup(ctx, "team")); len(g.Members) != 1 || g.Members[0] != "robot" {
		t.Error(g)
	}
	allowed := must[*SimulatePolicyResult](t)(a.SimulatePolicy(ctx, SimulatePolicyRequest{User: "robot", Action: "s3:GetObject", Resource: "arn:aws:s3:::go-admin/x"}))
	if !allowed.Allowed {
		t.Error(allowed)
	}

	key := must[*NewAccessKey](t)(a.CreateAccessKey(ctx, "robot", CreateAccessKeyRequest{Description: Ptr("go")}))
	config := Config{Endpoint: f.config.Endpoint, AccessKey: key.AccessKeyID, SecretKey: key.SecretKey}
	robot, robotAdmin := must[*Client](t)(NewClient(config)), must[*Admin](t)(NewAdmin(config))
	if s := f.text(robot, "file"); s != "sent" {
		t.Error(s)
	}
	if _, err := robot.Upload(ctx, f.bucket, "x", strings.NewReader("x"), 1, nil); !isError(err, 403, "AccessDenied") {
		t.Error(err)
	}
	if _, err := robotAdmin.ListUsers(ctx); !isError(err, 403, "AccessDenied") {
		t.Error(err)
	}
	f.ok(a.SetAccessKeyStatus(ctx, key.AccessKeyID, SetAccessKeyStatusRequest{Status: "inactive"}))
	if _, err := robot.Download(ctx, f.bucket, "file"); !hasStatus(err, 403) {
		t.Error(err)
	}
	f.ok(a.DeleteAccessKey(ctx, key.AccessKeyID))
	f.ok(a.RemoveGroupMember(ctx, "team", "robot"))
	f.ok(a.DeleteGroup(ctx, "team"))
	f.ok(a.DeleteUser(ctx, "robot"))
	f.ok(a.DeletePolicy(ctx, "read-go"))

	rules := []LifecycleRule{{ID: "r", ExpireDays: Ptr(int64(1))}}
	f.ok(a.SetBucketLifecycle(ctx, f.bucket, SetBucketLifecycleRequest{Rules: rules}))
	if l := must[*GetBucketLifecycleResult](t)(a.GetBucketLifecycle(ctx, f.bucket)); len(l.Rules) != 1 || *l.Rules[0].ExpireDays != 1 {
		t.Error(l)
	}
	f.ok(a.SetBucketTags(ctx, f.bucket, SetBucketTagsRequest{Tags: map[string]string{"team": "media"}}))
	var bucket struct{ Tags map[string]string }
	f.ok(json.Unmarshal(*must[*json.RawMessage](t)(a.GetBucket(ctx, f.bucket)), &bucket))
	if bucket.Tags["team"] != "media" {
		t.Error(bucket)
	}
	f.ok(a.SetObjectTags(ctx, f.bucket, SetObjectTagsRequest{Key: "file", Tags: map[string]string{"a": "b"}}))
	if v := must[*ListObjectVersionsResult](t)(a.ListObjectVersions(ctx, f.bucket, ListObjectVersionsRequest{Key: "file"})); len(v.Versions) != 1 {
		t.Error(v)
	}
	if c := must[*Cluster](t)(a.GetCluster(ctx)); c.Scrub.Days != 30 {
		t.Error(c)
	}
	var list ListBucketsResult
	f.ok(a.Do(ctx, "GET", "/buckets", nil, nil, &list))
	if len(list.Buckets) != 1 {
		t.Error(list)
	}
	if err := a.DeleteBucket(ctx, f.bucket); !hasStatus(err, 409) {
		t.Error(err)
	}
}

// Object lock can be on with a default time or without one.
func TestObjectLock(t *testing.T) {
	a := must[*Admin](t)(NewAdmin(serverConfig(t)))
	const name = "go-lock"
	ok := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	ok(a.CreateBucket(ctx, CreateBucketRequest{Name: name}))
	defer func() { ok(a.DeleteBucket(ctx, name)) }()

	month := &SetBucketObjectLockDefault{Mode: "GOVERNANCE", Period: 30}
	for _, want := range []*SetBucketObjectLockDefault{nil, month, nil} {
		ok(a.SetBucketObjectLock(ctx, name, SetBucketObjectLockRequest{Default: want}))
		var bucket struct {
			Lock *struct{ Default *SetBucketObjectLockDefault } `json:"object_lock"`
		}
		text := *must[*json.RawMessage](t)(a.GetBucket(ctx, name))
		ok(json.Unmarshal(text, &bucket))
		if bucket.Lock == nil || (bucket.Lock.Default == nil) != (want == nil) || want != nil && *bucket.Lock.Default != *want {
			t.Errorf("want the default %+v: %s", want, text)
		}
	}
}
