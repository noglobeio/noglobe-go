package noglobe

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	algorithm = "AWS4-HMAC-SHA256"
	unsigned  = "UNSIGNED-PAYLOAD"
	dateForm  = "20060102T150405Z"
)

// signer makes signatures of AWS Signature Version 4 for the service s3.
type signer struct {
	accessKey, region string

	// start is the first step of the signing key. It is a function, so that no
	// way of printing a client shows the secret key.
	start func() []byte
}

func newSigner(accessKey, secretKey, region string) signer {
	return signer{accessKey, region, func() []byte { return []byte("AWS4" + secretKey) }}
}

// scope is what a signature of this day is valid for.
func (s signer) scope(date string) string {
	return date[:8] + "/" + s.region + "/s3/aws4_request"
}

// sign returns the signature of a canonical request.
func (s signer) sign(date, canonical string) string {
	key := s.start()
	for _, part := range []string{date[:8], s.region, "s3", "aws4_request"} {
		key = mac(key, part)
	}
	digest := sha256.Sum256([]byte(canonical))
	text := strings.Join([]string{algorithm, date, s.scope(date), hex.EncodeToString(digest[:])}, "\n")
	return hex.EncodeToString(mac(key, text))
}

// signPolicy returns the signature of a base64 POST policy document.
func (s signer) signPolicy(date, policy string) string {
	key := s.start()
	for _, part := range []string{date[:8], s.region, "s3", "aws4_request"} {
		key = mac(key, part)
	}
	return hex.EncodeToString(mac(key, policy))
}

func mac(key []byte, text string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(text))
	return h.Sum(nil)
}

// authorize signs a request in its headers. path and query are the text that is
// sent, hash is the SHA-256 of the body or UNSIGNED-PAYLOAD.
func (s signer) authorize(r *http.Request, path, query, hash string, at time.Time) {
	date := at.UTC().Format(dateForm)
	r.Header.Set("X-Amz-Date", date)
	r.Header.Set("X-Amz-Content-Sha256", hash)

	values := map[string]string{"host": r.Host}
	names := []string{"host"}
	for name, value := range r.Header {
		name = strings.ToLower(name)
		if name == "content-type" || strings.HasPrefix(name, "x-amz-") || strings.HasPrefix(name, "x-noglobe-") {
			values[name] = strings.Join(value, ",")
			names = append(names, name)
		}
	}
	slices.Sort(names)
	var headers strings.Builder
	for _, name := range names {
		// Several spaces count as one here, but are sent as they are.
		headers.WriteString(name + ":" + strings.Join(strings.Fields(values[name]), " ") + "\n")
	}
	signed := strings.Join(names, ";")

	canonical := strings.Join([]string{r.Method, path, query, headers.String(), signed, hash}, "\n")
	r.Header.Set("Authorization", algorithm+" Credential="+s.accessKey+"/"+s.scope(date)+
		", SignedHeaders="+signed+", Signature="+s.sign(date, canonical))
}

// link returns an address that carries its signature in the query.
func (s signer) link(o origin, method, path string, expiresIn time.Duration, q query, at time.Time) string {
	date := at.UTC().Format(dateForm)
	all := query{
		"X-Amz-Algorithm":     {algorithm},
		"X-Amz-Credential":    {s.accessKey + "/" + s.scope(date)},
		"X-Amz-Date":          {date},
		"X-Amz-Expires":       {wholeSeconds(expiresIn)},
		"X-Amz-SignedHeaders": {"host"},
	}
	for name, values := range q {
		all[name] = values
	}
	text := all.encode()
	canonical := strings.Join([]string{method, path, text, "host:" + o.host + "\n", "host", unsigned}, "\n")
	return o.String() + path + "?" + text + "&X-Amz-Signature=" + s.sign(date, canonical)
}

func wholeSeconds(d time.Duration) string {
	return strconv.FormatInt(int64(d/time.Second), 10)
}

// encode writes every byte except A-Z a-z 0-9 - . _ ~ as %XX. The functions of
// net/url leave more characters as they are, but the server signs this form.
func encode(s string) string {
	const digits = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9' || strings.IndexByte("-._~", c) >= 0 {
			b.WriteByte(c)
		} else {
			b.Write([]byte{'%', digits[c>>4], digits[c&15]})
		}
	}
	return b.String()
}
