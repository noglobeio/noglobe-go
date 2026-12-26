// Package noglobe is a client for the management API of noglobe. For objects,
// use an S3 SDK with the settings from [Client.S3Settings].
package noglobe

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Error is an answer that refuses a call.
type Error struct {
	Status  int
	Code    string // stable, for example "AccessDenied"
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("noglobe: %s (%s, HTTP %d)", e.Message, e.Code, e.Status)
}

// IsCode tells whether err is an [Error] with this code.
func IsCode(err error, code string) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == code
}

// Ptr returns a pointer to v, for optional arguments.
func Ptr[T any](v T) *T { return &v }

// Client is safe for concurrent use after signing in.
type Client struct {
	origin string
	http   *http.Client

	mu     sync.Mutex
	cookie string
	csrf   string
}

// New returns a client for an address such as "https://storage.example.com".
// Without an httpClient, one with sensible timeouts is used.
func New(address string, httpClient *http.Client) (*Client, error) {
	u, err := url.Parse(address)
	if err != nil {
		return nil, err
	}
	if u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		return nil, fmt.Errorf("noglobe: %q is not an http(s) address", address)
	}
	c := http.Client{}
	if httpClient != nil {
		c = *httpClient
	} else {
		t := http.DefaultTransport.(*http.Transport).Clone()
		t.ResponseHeaderTimeout = time.Minute
		c.Transport = t
	}
	// The API never redirects; following one could give away the session.
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Client{origin: u.Scheme + "://" + u.Host, http: &c}, nil
}

// SecondFactor is one of: the TOTP secret, a current code, a recovery code.
type SecondFactor struct {
	Secret       string
	Code         string
	RecoveryCode string
}

// Login signs in. mfa is needed if the account has a second factor.
func (c *Client) Login(ctx context.Context, user, password string, mfa *SecondFactor) (*Session, error) {
	s := new(Session)
	err := c.Do(ctx, "POST", "/auth/login", nil, map[string]string{"user": user, "password": password}, s)
	if err != nil || s.Status != "mfa_required" {
		return s, err
	}
	if mfa == nil {
		return nil, &Error{401, "MfaRequired", "this account needs a second factor"}
	}
	body := map[string]string{}
	switch {
	case mfa.Secret != "":
		code, err := TOTP(mfa.Secret, time.Now())
		if err != nil {
			return nil, err
		}
		body["code"] = code
	case mfa.Code != "":
		body["code"] = mfa.Code
	default:
		body["recovery_code"] = mfa.RecoveryCode
	}
	s = new(Session)
	return s, c.Do(ctx, "POST", "/auth/mfa", nil, body, s)
}

// Logout ends the session.
func (c *Client) Logout(ctx context.Context) error {
	err := c.Do(ctx, "POST", "/auth/logout", nil, struct{}{}, nil)
	if err == nil {
		c.mu.Lock()
		c.cookie, c.csrf = "", ""
		c.mu.Unlock()
	}
	return err
}

// TOTP returns the code for a secret in base32 at a time.
func TOTP(secret string, at time.Time) (string, error) {
	clean := strings.ToUpper(strings.NewReplacer(" ", "", "-", "", "=", "").Replace(secret))
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(clean)
	if err != nil {
		return "", errors.New("noglobe: the TOTP secret is not base32")
	}
	mac := hmac.New(sha1.New, key)
	_ = binary.Write(mac, binary.BigEndian, at.Unix()/30)
	h := mac.Sum(nil)
	n := binary.BigEndian.Uint32(h[h[19]&15:]) & 0x7fffffff
	return fmt.Sprintf("%06d", n%1_000_000), nil
}

// S3Settings are what an S3 SDK needs to know. Addressing is by path.
type S3Settings struct {
	Endpoint        string
	Region          string
	AccessKeyID     string
	SecretAccessKey string
	UsePathStyle    bool
}

// S3Settings returns the settings for an access key.
func (c *Client) S3Settings(key *NewAccessKey, region string) S3Settings {
	return S3Settings{c.origin, region, key.AccessKeyID, key.SecretKey, true}
}

type query url.Values

func (q query) set(k string, v any) { url.Values(q).Set(k, fmt.Sprint(v)) }

func path(format string, values ...string) string {
	escaped := make([]any, len(values))
	for i, v := range values {
		escaped[i] = url.PathEscape(v)
	}
	return fmt.Sprintf(format, escaped...)
}

func (c *Client) send(ctx context.Context, method, path string, q query, body io.Reader, size int64, contentType string) (*http.Response, error) {
	address := c.origin + "/_noglobe/v1" + path
	if len(q) > 0 {
		address += "?" + url.Values(q).Encode()
	}
	r, err := http.NewRequestWithContext(ctx, method, address, body)
	if err != nil {
		return nil, err
	}
	if body != nil {
		r.ContentLength = size
		if size == 0 {
			r.Body = http.NoBody
		}
		r.Header.Set("Content-Type", contentType)
	}
	r.Header.Set("Origin", c.origin)
	c.mu.Lock()
	if c.cookie != "" {
		r.Header.Set("Cookie", c.cookie)
	}
	if c.csrf != "" && method != http.MethodGet {
		r.Header.Set("X-CSRF-Token", c.csrf)
	}
	c.mu.Unlock()
	a, err := c.http.Do(r)
	if err != nil {
		return nil, err
	}
	if v := a.Header.Get("Set-Cookie"); v != "" {
		c.mu.Lock()
		c.cookie, _, _ = strings.Cut(v, ";")
		c.mu.Unlock()
	}
	if a.StatusCode/100 == 2 {
		return a, nil
	}
	defer a.Body.Close()
	text, _ := io.ReadAll(io.LimitReader(a.Body, 1<<16))
	var known struct{ Error, Message string }
	if json.Unmarshal(text, &known) != nil || known.Error == "" {
		known.Error, known.Message = "Unknown", strings.TrimSpace(string(text[:min(len(text), 200)]))
	}
	return nil, &Error{a.StatusCode, known.Error, known.Message}
}

func (c *Client) read(a *http.Response, out any) error {
	defer a.Body.Close()
	text, err := io.ReadAll(a.Body)
	if err != nil || len(text) == 0 {
		return err
	}
	var s struct {
		CSRF string `json:"csrf_token"`
	}
	if json.Unmarshal(text, &s) == nil && s.CSRF != "" {
		c.mu.Lock()
		c.csrf = s.CSRF
		c.mu.Unlock()
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(text, out)
}

// Do makes any call of the API; the named methods use it. body and out may be nil.
func (c *Client) Do(ctx context.Context, method, path string, q map[string][]string, body, out any) error {
	var data io.Reader
	var size int64
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		data, size = bytes.NewReader(b), int64(len(b))
	}
	a, err := c.send(ctx, method, path, q, data, size, "application/json")
	if err != nil {
		return err
	}
	return c.read(a, out)
}

func (c *Client) upload(ctx context.Context, method, path string, q query, data io.Reader, size int64, out any) error {
	a, err := c.send(ctx, method, path, q, data, size, "application/octet-stream")
	if err != nil {
		return err
	}
	return c.read(a, out)
}

func (c *Client) stream(ctx context.Context, method, path string, q query) (io.ReadCloser, error) {
	a, err := c.send(ctx, method, path, q, nil, 0, "")
	if err != nil {
		return nil, err
	}
	return a.Body, nil
}
