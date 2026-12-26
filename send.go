package noglobe

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	connectTime = 10 * time.Second
	silentTime  = 60 * time.Second
	attempts    = 3
)

// emptyHash is the SHA-256 of nothing.
const emptyHash = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

// defaultTransport is shared, so that many clients do not mean many idle
// connections.
var defaultTransport = newTransport(silentTime)

// newTransport returns a transport whose connections may be silent for a time.
// It speaks HTTP/1.1, where the silence of a connection is the silence of one
// request.
func newTransport(silent time.Duration) *http.Transport {
	return &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			c, err := (&net.Dialer{Timeout: connectTime}).DialContext(ctx, network, address)
			if err != nil {
				return nil, err
			}
			return silenceLimit{c, silent}, nil
		},
		TLSHandshakeTimeout: connectTime,
		MaxIdleConnsPerHost: 64,
		IdleConnTimeout:     silent / 2,
	}
}

// silenceLimit is a connection that fails after a time without any data in
// either direction, however long the whole transfer takes.
type silenceLimit struct {
	net.Conn
	silent time.Duration
}

func (c silenceLimit) Read(p []byte) (int, error) {
	if err := c.SetDeadline(time.Now().Add(c.silent)); err != nil {
		return 0, err
	}
	return c.Conn.Read(p)
}

func (c silenceLimit) Write(p []byte) (int, error) {
	if err := c.SetDeadline(time.Now().Add(c.silent)); err != nil {
		return 0, err
	}
	return c.Conn.Write(p)
}

// query holds the parameters of an address.
type query map[string][]string

func (q query) set(name string, value any) { q[name] = []string{fmt.Sprint(value)} }

// encode returns the query sorted and encoded as it is signed.
func (q query) encode() string {
	var pairs [][2]string
	for name, values := range q {
		for _, v := range values {
			pairs = append(pairs, [2]string{encode(name), encode(v)})
		}
	}
	slices.SortFunc(pairs, func(a, b [2]string) int { return slices.Compare(a[:], b[:]) })
	var b strings.Builder
	for i, p := range pairs {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(p[0] + "=" + p[1])
	}
	return b.String()
}

// connection signs and sends; what both clients have in common.
type connection struct {
	origin origin
	http   *http.Client
	signer signer
}

func (c *connection) String() string {
	return fmt.Sprintf("%s, region %s", c.origin, c.signer.region)
}

type request struct {
	method string
	path   string // encoded, as it is signed and sent
	query  query
	header http.Header
	body   io.Reader // may be nil
	size   int64     // of the body
	repeat bool      // sending it twice does no harm
}

// send returns the answer if it is a success; the caller closes its body.
func (c *connection) send(ctx context.Context, q request) (*http.Response, error) {
	b, err := newContent(ctx, q.body, q.size)
	if err != nil {
		return nil, err
	}
	for attempt := 1; ; attempt++ {
		again := q.repeat && b.repeatable() && attempt < attempts
		r, err := c.try(ctx, q, b)
		if err == nil {
			return r, nil
		}
		var refused *Error
		if errors.As(err, &refused) {
			again = again && slices.Contains([]int{500, 502, 503, 504}, refused.Status)
		} else {
			again = again && b.failure() == nil && ctx.Err() == nil
		}
		if !again {
			return nil, err
		}
		if err := sleep(ctx, pause(attempt)); err != nil {
			return nil, err
		}
	}
}

// pause is about 0.2 s after the first attempt and 0.6 s after the second.
func pause(attempt int) time.Duration {
	d := 200 * time.Millisecond
	for ; attempt > 1; attempt-- {
		d *= 3
	}
	return d/2 + rand.N(d)
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// try sends a request once. The answer is a success.
func (c *connection) try(ctx context.Context, q request, b *content) (*http.Response, error) {
	text := q.query.encode()
	address := c.origin.String() + q.path
	if text != "" {
		address += "?" + text
	}
	r, err := http.NewRequestWithContext(ctx, q.method, address, nil)
	if err != nil {
		return nil, err
	}
	for name, values := range q.header {
		r.Header[name] = values
	}
	// Otherwise net/http asks for gzip and unpacks it, and sizes do not fit.
	r.Header.Set("Accept-Encoding", "identity")
	c.signer.authorize(r, q.path, text, b.hash, time.Now())

	body, err := b.open(ctx)
	if err != nil {
		return nil, err
	}
	r.Body, r.ContentLength = body, b.size
	answer, err := c.http.Do(r)
	if b.unwatch != nil {
		defer b.unwatch()
	}
	if err == nil && answer.StatusCode/100 == 2 {
		return answer, nil
	}
	// The server may refuse a body before it has all of it. Its answer has to be
	// read first: the connection ends when the body stops.
	if err == nil {
		err = failure(answer)
	}
	b.stop()
	if e := b.failure(); e != nil {
		var refused *Error
		if !errors.As(err, &refused) {
			return nil, e
		}
	}
	return nil, err
}

// content is the body of a request. One that can seek is read once for its
// digest and once for each attempt; any other is read once and not signed.
type content struct {
	reader io.Reader
	size   int64
	hash   string
	seeker io.Seeker // nil if the reader cannot go back
	start  int64
	last   *exactReader

	// Only if there is no seeker:
	pipe    *io.PipeReader // around last
	unwatch func() bool    // the context no longer closes the pipe
}

func newContent(ctx context.Context, r io.Reader, size int64) (*content, error) {
	if size < 0 || r == nil && size > 0 {
		return nil, errors.New("noglobe: the body needs a reader and its size")
	}
	b := &content{reader: r, size: size, hash: emptyHash}
	if r == nil {
		return b, nil
	}
	// A pipe is an *os.File too, but it cannot seek.
	if s, ok := r.(io.Seeker); ok {
		if start, err := s.Seek(0, io.SeekCurrent); err == nil {
			b.seeker, b.start = s, start
		}
	}
	if b.seeker == nil && size > 0 {
		b.hash = unsigned
		return b, nil
	}
	h := sha256.New()
	if _, err := io.Copy(h, &exactReader{ctx: ctx, r: r, left: size}); err != nil {
		return nil, err
	}
	b.hash = hex.EncodeToString(h.Sum(nil))
	return b, nil
}

func (b *content) repeatable() bool { return b.size == 0 || b.seeker != nil }

// open returns the body for one attempt.
func (b *content) open(ctx context.Context) (io.ReadCloser, error) {
	if b.size == 0 {
		return http.NoBody, nil
	}
	if b.seeker != nil {
		if _, err := b.seeker.Seek(b.start, io.SeekStart); err != nil {
			return nil, err
		}
	}
	b.last = &exactReader{ctx: ctx, r: b.reader, left: b.size}
	if b.seeker != nil {
		return b.last, nil
	}
	// A stream may block for long, and net/http waits for the end of a read even
	// if the request is canceled. A read from a pipe ends when it is closed.
	out, in := io.Pipe()
	b.pipe = out
	b.unwatch = context.AfterFunc(ctx, func() { out.CloseWithError(ctx.Err()) })
	go func(r io.Reader) {
		_, err := io.Copy(in, r)
		in.CloseWithError(err)
	}(b.last)
	return out, nil
}

// stop keeps net/http, which may still send after it has an answer, from
// reading any more.
func (b *content) stop() {
	if b.last == nil {
		return
	}
	if b.seeker != nil {
		b.last.stop()
	} else {
		b.pipe.Close()
	}
}

// failure tells why the body could not be read, if that was the reason.
func (b *content) failure() error {
	if b.last == nil {
		return nil
	}
	return b.last.failure()
}

var (
	errShort   = errors.New("noglobe: the data is shorter than its size")
	errLong    = errors.New("noglobe: the data is longer than its size")
	errStopped = errors.New("noglobe: the request has ended")
)

// exactReader fails if a reader does not have exactly the expected length. It
// finds out before it hands over the last piece, so that a request with a
// wrong length is never complete.
type exactReader struct {
	ctx context.Context

	reading sync.Mutex // held while r is read
	r       io.Reader
	left    int64
	stopped bool

	mu  sync.Mutex
	err error // the end or a failure; the next reads return it too
}

func (e *exactReader) Read(p []byte) (int, error) {
	e.reading.Lock()
	defer e.reading.Unlock()
	if e.stopped {
		return 0, errStopped
	}
	e.mu.Lock()
	err := e.err
	e.mu.Unlock()
	if err != nil || len(p) == 0 {
		return 0, err
	}
	if err := e.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := e.read(p)
	if err != nil {
		e.mu.Lock()
		e.err = err
		e.mu.Unlock()
		if err != io.EOF {
			n = 0
		}
	}
	return n, err
}

func (e *exactReader) read(p []byte) (n int, err error) {
	if e.left > 0 {
		n, err = e.r.Read(p[:min(int64(len(p)), e.left)])
		e.left -= int64(n)
		if e.left > 0 {
			if err == io.EOF {
				err = errShort
			}
			return n, err
		}
	}
	if err == nil {
		var more [1]byte
		if _, err = io.ReadFull(e.r, more[:]); err == nil {
			err = errLong
		}
	}
	return n, err
}

// Close does not close the reader: it belongs to the caller.
func (e *exactReader) Close() error { return nil }

func (e *exactReader) stop() {
	e.reading.Lock()
	e.stopped = true
	e.reading.Unlock()
}

func (e *exactReader) failure() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.err == io.EOF {
		return nil
	}
	return e.err
}
