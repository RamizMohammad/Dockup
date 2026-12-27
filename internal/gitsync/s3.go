package gitsync

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

// S3 is a bucket on Amazon S3 or an S3-compatible service (Cloudflare R2,
// Backblaze B2, MinIO, Wasabi, DigitalOcean Spaces…). Requests are signed
// with AWS Signature Version 4; no SDK is needed.
type S3 struct {
	Endpoint  string // "" = Amazon S3; otherwise https://host[:port] of the service
	Region    string // "" = us-east-1 (R2 uses auto)
	Bucket    string
	AccessKey string
	SecretKey string
}

var httpc = &http.Client{Timeout: 0} // uploads can be long; requests carry their own context

func (s S3) region() string {
	if s.Region == "" {
		return "us-east-1"
	}
	return s.Region
}

// CheckS3 validates the non-secret settings.
func CheckS3(s S3) error {
	if s.Bucket == "" || strings.ContainsAny(s.Bucket, "/ ?#") {
		return errors.New("enter a bucket name (no slashes)")
	}
	if s.Endpoint != "" {
		u, err := url.Parse(s.Endpoint)
		if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" {
			return errors.New("the endpoint must be like https://s3.example.com, with no path")
		}
		if u.Scheme == "http" && !strings.HasPrefix(u.Hostname(), "127.") && u.Hostname() != "localhost" {
			return errors.New("the endpoint must use https://")
		}
	}
	return nil
}

// target is the URL of key: virtual-hosted on Amazon, path-style elsewhere
// (which MinIO needs and the other services accept).
func (s S3) target(key string) *url.URL {
	if s.Endpoint == "" {
		return &url.URL{Scheme: "https", Host: s.Bucket + ".s3." + s.region() + ".amazonaws.com", Path: "/" + key}
	}
	u, _ := url.Parse(strings.TrimRight(s.Endpoint, "/"))
	u.Path = "/" + s.Bucket
	if key != "" {
		u.Path += "/" + key
	}
	return u
}

// uriEncode encodes like SigV4 wants: every byte but unreserved ones, and
// "/" kept when path is set.
func uriEncode(v string, path bool) string {
	var b strings.Builder
	for i := 0; i < len(v); i++ {
		c := v[i]
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.' || c == '~' || (path && c == '/') {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func hmacSHA(key []byte, v string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(v))
	return m.Sum(nil)
}

// do sends one signed request. bodyHash is the hex SHA-256 of the body.
func (s S3) do(ctx context.Context, method, key string, query url.Values, body io.Reader, size int64, bodyHash string, hdr map[string]string) (*http.Response, error) {
	u := s.target(key)
	canonPath := uriEncode(u.Path, true)
	u.RawPath = canonPath
	var qs []string
	for k, vs := range query {
		for _, v := range vs {
			qs = append(qs, uriEncode(k, false)+"="+uriEncode(v, false))
		}
	}
	sort.Strings(qs)
	u.RawQuery = strings.Join(qs, "&")
	now := time.Now().UTC()
	amzDate, day := now.Format("20060102T150405Z"), now.Format("20060102")
	h := map[string]string{"host": u.Host, "x-amz-content-sha256": bodyHash, "x-amz-date": amzDate}
	for k, v := range hdr {
		h[strings.ToLower(k)] = v
	}
	var names []string
	for k := range h {
		names = append(names, k)
	}
	sort.Strings(names)
	var ch strings.Builder
	for _, k := range names {
		ch.WriteString(k + ":" + strings.TrimSpace(h[k]) + "\n")
	}
	signed := strings.Join(names, ";")
	creq := strings.Join([]string{method, canonPath, u.RawQuery, ch.String(), signed, bodyHash}, "\n")
	scope := day + "/" + s.region() + "/s3/aws4_request"
	sum := sha256.Sum256([]byte(creq))
	sts := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + hex.EncodeToString(sum[:])
	k := hmacSHA([]byte("AWS4"+s.SecretKey), day)
	k = hmacSHA(k, s.region())
	k = hmacSHA(k, "s3")
	k = hmacSHA(k, "aws4_request")
	sig := hex.EncodeToString(hmacSHA(k, sts))
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.ContentLength = size
	}
	for _, k := range names {
		if k != "host" {
			req.Header.Set(k, h[k])
		}
	}
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+s.AccessKey+"/"+scope+", SignedHeaders="+signed+", Signature="+sig)
	return httpc.Do(req)
}

// s3Err reads the service's error message.
func s3Err(resp *http.Response) error {
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	var e struct {
		Code    string `xml:"Code"`
		Message string `xml:"Message"`
	}
	xml.Unmarshal(b, &e)
	msg := strings.TrimSpace(e.Code + ": " + e.Message)
	if e.Code == "" {
		msg = resp.Status
	}
	switch e.Code {
	case "SignatureDoesNotMatch":
		msg += " (check the secret key, and the region: R2 uses auto)"
	case "PermanentRedirect", "AuthorizationHeaderMalformed":
		msg += " (the bucket is in another region: set the region it was made in)"
	case "NoSuchBucket":
		msg += " (check the bucket name and the endpoint)"
	}
	return fmt.Errorf("storage answered %d: %s", resp.StatusCode, msg)
}

const emptyHash = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

// Put uploads the file at path as key.
func (s S3) Put(ctx context.Context, key, path, contentType string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	if fi.Size() > 5<<30 {
		return errors.New("the archive is larger than 5 GB, the most one S3 upload takes")
	}
	hs := sha256.New()
	if _, err := io.Copy(hs, f); err != nil {
		return err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	resp, err := s.do(ctx, "PUT", key, nil, f, fi.Size(), hex.EncodeToString(hs.Sum(nil)), map[string]string{"content-type": contentType})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return s3Err(resp)
	}
	return nil
}

// Delete removes key. A key that is already gone is not an error.
func (s S3) Delete(ctx context.Context, key string) error {
	resp, err := s.do(ctx, "DELETE", key, nil, nil, 0, emptyHash, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 && resp.StatusCode != 404 {
		return s3Err(resp)
	}
	return nil
}

// Probe lists at most one key, which proves the keys, region and bucket.
func (s S3) Probe(ctx context.Context) error {
	resp, err := s.do(ctx, "GET", "", url.Values{"list-type": {"2"}, "max-keys": {"1"}}, nil, 0, emptyHash, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return s3Err(resp)
	}
	return nil
}
