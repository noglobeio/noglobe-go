package noglobe

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func must[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func TestTOTP(t *testing.T) { // RFC 6238
	if c := must[string](t)(TOTP("GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", time.Unix(59, 0))); c != "287082" {
		t.Fatal(c)
	}
}

// Needs a fresh test instance: NOGLOBE_TEST_ADDRESS and NOGLOBE_TEST_PASSWORD
// of its root user, who has no second factor yet.
func TestServer(t *testing.T) {
	address, password := os.Getenv("NOGLOBE_TEST_ADDRESS"), os.Getenv("NOGLOBE_TEST_PASSWORD")
	if address == "" {
		t.Skip("NOGLOBE_TEST_ADDRESS is not set")
	}
	ctx := context.Background()
	ok := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	c := must[*Client](t)(New(address, nil))
	if _, err := c.Login(ctx, "root", "wrong password", nil); err == nil || err.(*Error).Status != 401 {
		t.Fatal(err)
	}
	if s := must[*Session](t)(c.Login(ctx, "root", password, nil)); s.Status != "mfa_enrollment_required" {
		t.Fatal(s.Status)
	}
	e := must[*StartMfaEnrollmentResult](t)(c.StartMFAEnrollment(ctx, StartMfaEnrollmentRequest{}))
	code := must[string](t)(TOTP(e.Secret, time.Now()))
	f := must[*FinishMfaEnrollmentResult](t)(c.FinishMFAEnrollment(ctx, FinishMfaEnrollmentRequest{EnrollmentToken: e.EnrollmentToken, Code: code}))

	ok(c.CreateBucket(ctx, CreateBucketRequest{Name: "go-test", Versioning: Ptr(true)}))
	put := func(body string, over bool) error {
		_, err := c.PutObject(ctx, "go-test", PutObjectRequest{Key: "a b/ü?.txt", Overwrite: &over}, strings.NewReader(body), int64(len(body)))
		return err
	}
	ok(put("one", false))
	if err := put("two", false); !IsCode(err, "ObjectExists") {
		t.Fatal(err)
	}
	ok(put("two", true))
	r := must[io.ReadCloser](t)(c.GetObject(ctx, "go-test", GetObjectRequest{Key: "a b/ü?.txt"}))
	if b := must[[]byte](t)(io.ReadAll(r)); string(b) != "two" {
		t.Fatal(string(b))
	}
	ok(r.Close())
	up := must[*BeginUploadResult](t)(c.BeginUpload(ctx, "go-test", BeginUploadRequest{Key: "large"}))
	pieces, parts := []string{strings.Repeat("1", 5<<20), strings.Repeat("2", 100)}, []CompleteUploadPart{}
	for i, p := range pieces {
		n := int64(i + 1)
		done := must[*UploadPartResult](t)(c.UploadPart(ctx, "go-test", UploadPartRequest{Key: "large", ID: up.ID, Part: n}, strings.NewReader(p), int64(len(p))))
		parts = append(parts, CompleteUploadPart{Part: n, Etag: done.Etag})
	}
	must[*CompleteUploadResult](t)(c.CompleteUpload(ctx, "go-test", CompleteUploadRequest{Key: "large", ID: up.ID, Parts: parts}))
	r = must[io.ReadCloser](t)(c.GetObject(ctx, "go-test", GetObjectRequest{Key: "large"}))
	if b := must[[]byte](t)(io.ReadAll(r)); string(b) != strings.Join(pieces, "") {
		t.Fatal("the large object differs")
	}
	ok(r.Close())
	v := must[*ListObjectVersionsResult](t)(c.ListObjectVersions(ctx, "go-test", ListObjectVersionsRequest{Key: "a b/ü?.txt"}))
	if len(v.Versions) != 2 || *v.Versions[1].Size != 3 {
		t.Fatal(v)
	}
	ok(c.CreateUser(ctx, CreateUserRequest{Name: "robot"}))
	key := must[*NewAccessKey](t)(c.CreateKey(ctx, "root", CreateKeyRequest{Description: Ptr("go")}))
	if s := c.S3Settings(key, "us-east-1"); s.SecretAccessKey == "" || s.AccessKeyID != key.AccessKeyID {
		t.Fatal(s)
	}
	ok(c.DeleteKey(ctx, key.AccessKeyID))
	ok(c.DeleteUser(ctx, "robot"))
	rules := []LifecycleRule{{ID: "r", Enabled: true, Prefix: "x/", ExpireDays: Ptr(int64(3))}}
	ok(c.PutBucketLifecycle(ctx, "go-test", PutBucketLifecycleRequest{Rules: rules}))
	if l := must[*GetBucketLifecycleResult](t)(c.GetBucketLifecycle(ctx, "go-test")); *l.Rules[0].ExpireDays != 3 {
		t.Fatal(l)
	}
	ok(c.PutBucketTags(ctx, "go-test", PutBucketTagsRequest{Tags: map[string]string{"team": "media"}}))
	ok(c.CreateTarget(ctx, CreateTargetRequest{Name: "hook", Kind: "webhook", URL: "http://127.0.0.1:9/"}))
	note := []NotificationRule{{ID: "n", Target: "hook", Events: []string{"s3:ObjectCreated:*"}}}
	ok(c.PutBucketNotifications(ctx, "go-test", PutBucketNotificationsRequest{Rules: note}))
	n := must[*GetBucketNotificationsResult](t)(c.GetBucketNotifications(ctx, "go-test"))
	if n.Rules[0].Queue == nil || n.Rules[0].Queue.Waiting != 0 {
		t.Fatal(n)
	}
	ok(c.PutBucketNotifications(ctx, "go-test", PutBucketNotificationsRequest{Rules: n.Rules}))
	if l := must[*Cluster](t)(c.GetCluster(ctx)); l.Scrub.Days != 30 {
		t.Fatal(l)
	}
	ok(c.Logout(ctx))
	if _, err := c.ListBuckets(ctx); err == nil {
		t.Fatal("still signed in")
	}
	must[*Session](t)(c.Login(ctx, "root", password, &SecondFactor{RecoveryCode: f.RecoveryCodes[0]}))
}
