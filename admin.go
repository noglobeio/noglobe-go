package noglobe

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Admin administers buckets, users, access keys, policies and the cluster. Make
// one with [NewAdmin]. It is safe for concurrent use.
//
// Calls that administer people or the deployment need an access key that has a
// policy of its own with the iam: or admin: actions.
type Admin struct {
	conn *connection
}

// NewAdmin checks the configuration; it does not connect.
func NewAdmin(config Config) (*Admin, error) {
	conn, err := newConnection(config)
	if err != nil {
		return nil, err
	}
	return &Admin{conn}, nil
}

// String describes the client without its secret key.
func (a *Admin) String() string { return fmt.Sprintf("noglobe.Admin(%v)", a.conn) }

// GoString is the same as String.
func (a *Admin) GoString() string { return a.String() }

// Do makes any call of the management API; the methods with names use it. path
// comes after /_noglobe/v1 and is percent-encoded. body is sent as JSON and the
// answer is read into out; both may be nil.
func (a *Admin) Do(ctx context.Context, method, path string, q map[string][]string, body, out any) error {
	if !strings.HasPrefix(path, "/") {
		return errors.New("noglobe: a name in the path is missing, or the path does not begin with /")
	}
	// This is what net/http sends, and it has to be the text that is signed.
	if u, err := url.Parse(path); err != nil || u.EscapedPath() != path {
		return errors.New("noglobe: the path is not percent-encoded")
	}
	r := request{method: method, path: "/_noglobe/v1" + path, query: q, repeat: method == http.MethodGet}
	if body != nil {
		text, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r.body, r.size = bytes.NewReader(text), int64(len(text))
		r.header = http.Header{"Content-Type": {"application/json"}}
	}
	answer, err := a.conn.send(ctx, r)
	if err != nil {
		return err
	}
	defer answer.Body.Close()
	text, err := io.ReadAll(answer.Body)
	if err != nil || len(text) == 0 || out == nil {
		return err
	}
	return json.Unmarshal(text, out)
}

// path puts encoded names into a path. It returns "", which [Admin.Do] refuses,
// if one is missing: "/iam/users/" is another call than "/iam/users/{name}".
func path(format string, names ...string) string {
	encoded := make([]any, len(names))
	for i, name := range names {
		if name == "" || name == "." || name == ".." {
			return ""
		}
		encoded[i] = encode(name)
	}
	return fmt.Sprintf(format, encoded...)
}
