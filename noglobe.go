// Package noglobe stores files in noglobe object storage, makes links to them
// that end by themselves, and administers the storage.
//
// [Client] is for applications: files and links. [Admin] is for administration:
// buckets, users, access keys, policies and the cluster. Both sign each request
// with an access key; there is nothing to open or to close.
package noglobe

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Config says where the storage is and which access key to use.
type Config struct {
	// Endpoint is the address, such as "https://files.example.com": the S3
	// address for a [Client], the console address for an [Admin]. On a single
	// server both are the same.
	Endpoint string

	// AccessKey and SecretKey sign the requests.
	AccessKey string
	SecretKey string

	// Region is "us-east-1" if it is empty.
	Region string

	// PublicEndpoint is the address in links, if people reach the storage under
	// another one than the application. An Admin does not use it.
	PublicEndpoint string

	// HTTPClient sends the requests. Without one, connecting may take 10
	// seconds and a connection may be silent for 60. Redirects are never
	// followed. Its Timeout should stay 0: it would cut off long transfers.
	HTTPClient *http.Client
}

// Format prints the configuration without the secret key.
func (c Config) Format(f fmt.State, _ rune) {
	fmt.Fprintf(f, "noglobe.Config{Endpoint: %q, AccessKey: %q, SecretKey: (hidden), Region: %q, PublicEndpoint: %q}",
		c.Endpoint, c.AccessKey, c.Region, c.PublicEndpoint)
}

// Error is an answer of the server that refuses a request. Use [errors.As] to
// get it.
type Error struct {
	Status    int    // the HTTP status
	Code      string // stable, such as "NoSuchKey" or "AccessDenied"
	Message   string // for people
	RequestID string // finds the request in the log of the server
}

func (e *Error) Error() string {
	return fmt.Sprintf("noglobe: %s (%s, HTTP %d)", e.Message, e.Code, e.Status)
}

// Ptr returns a pointer to v, for optional fields of requests.
func Ptr[T any](v T) *T { return &v }

// failure reads an answer that is not a success, and closes it. The S3 API
// answers in XML, the management API in JSON, and HEAD without a body.
func failure(r *http.Response) *Error {
	defer r.Body.Close()
	text, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))

	e := &Error{Status: r.StatusCode, Message: http.StatusText(r.StatusCode), RequestID: r.Header.Get("X-Amz-Request-Id")}
	switch r.StatusCode {
	case http.StatusForbidden:
		e.Code = "AccessDenied"
	case http.StatusNotFound:
		e.Code = "NotFound"
	case http.StatusPreconditionFailed:
		e.Code = "PreconditionFailed"
	default:
		e.Code = "Unknown"
	}
	if e.Message == "" {
		e.Message = fmt.Sprintf("status %d", r.StatusCode)
	}

	var answer struct {
		Code    string `json:"error"`
		Message string `json:"message"`
	}
	if json.Unmarshal(text, &answer) != nil && xml.Unmarshal(text, &answer) != nil {
		return e
	}
	if answer.Code != "" {
		e.Code = answer.Code
	}
	if answer.Message != "" {
		e.Message = answer.Message
	}
	return e
}

// origin is an address without a path. The host is written as it is signed: in
// lower case, with the port unless it is the default of the scheme.
type origin struct {
	scheme, host string
}

func (o origin) String() string { return o.scheme + "://" + o.host }

var hostname = regexp.MustCompile(`^([a-z0-9._-]+|\[[0-9a-f:.]+\])$`)

func parseOrigin(name, address string) (origin, error) {
	// The address may hold a password, so the error does not repeat it.
	wrong := fmt.Errorf("noglobe: %s must be like https://files.example.com", name)
	u, err := url.Parse(address)
	if err != nil {
		return origin{}, wrong
	}
	if u.Scheme != "http" && u.Scheme != "https" || u.User != nil ||
		u.Path != "" && u.Path != "/" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return origin{}, wrong
	}
	host := strings.ToLower(u.Hostname())
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if !hostname.MatchString(host) {
		return origin{}, wrong
	}
	if u.Port() != "" {
		port, err := strconv.ParseUint(u.Port(), 10, 16)
		if err != nil {
			return origin{}, wrong
		}
		if !(u.Scheme == "http" && port == 80 || u.Scheme == "https" && port == 443) {
			host = fmt.Sprintf("%s:%d", host, port)
		}
	}
	return origin{u.Scheme, host}, nil
}

func newConnection(c Config) (*connection, error) {
	o, err := parseOrigin("Endpoint", c.Endpoint)
	if err != nil {
		return nil, err
	}
	if c.AccessKey == "" || c.SecretKey == "" {
		return nil, errors.New("noglobe: AccessKey and SecretKey are needed")
	}
	region := c.Region
	if region == "" {
		region = "us-east-1"
	}
	client := http.Client{Transport: defaultTransport}
	if c.HTTPClient != nil {
		client = *c.HTTPClient
	}
	// The signature would be wrong at another address, and the data somewhere else.
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &connection{origin: o, http: &client, signer: newSigner(c.AccessKey, c.SecretKey, region)}, nil
}
