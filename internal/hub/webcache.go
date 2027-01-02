package hub

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Web caching, all of it in the browser: no cache service on the hub.
//
// Page reads: the JSON the list pages poll carries an ETag of its own body.
// The browser revalidates every time (private, no-cache) and the hub answers
// 304 Not Modified when nothing changed, so an unchanged list is not sent
// again. The tag comes from the body the account may see, so two accounts
// never match each other's answer, and "private" keeps shared proxies out.
//
// The app shell: index.html names app.js, style.css and theme.js with ?v=
// and a hash of their content. Those addresses are cached for a year and
// never asked again; a new build changes the hash, so the browser fetches
// the new files at once. index.html itself is revalidated on every load.
// Fonts and brand images keep a week; every static file has an ETag.

var etagPaths = []*regexp.Regexp{
	regexp.MustCompile(`^/api/dashboard$`),
	regexp.MustCompile(`^/api/servers$`),
	regexp.MustCompile(`^/api/syncs$`),
	regexp.MustCompile(`^/api/syncs/[^/]+$`),
	regexp.MustCompile(`^/api/projects$`),
	regexp.MustCompile(`^/api/projects/[^/]+$`),
	regexp.MustCompile(`^/api/projects/[^/]+/previews$`),
	regexp.MustCompile(`^/api/builds$`),
	regexp.MustCompile(`^/api/builds/[^/]+$`),
	regexp.MustCompile(`^/api/approvals$`),
	regexp.MustCompile(`^/api/audit$`),
}

func etagOK(r *http.Request) bool {
	if r.Method != http.MethodGet || r.URL.Query().Get("format") != "" {
		return false
	}
	for _, re := range etagPaths {
		if re.MatchString(r.URL.Path) {
			return true
		}
	}
	return false
}

// bufWriter holds a response so its ETag can be worked out before it is sent.
type bufWriter struct {
	hd   http.Header
	code int
	buf  bytes.Buffer
}

func (b *bufWriter) Header() http.Header         { return b.hd }
func (b *bufWriter) WriteHeader(code int)        { b.code = code }
func (b *bufWriter) Write(p []byte) (int, error) { return b.buf.Write(p) }

func etagOf(p []byte) string {
	s := sha256.Sum256(p)
	return `"` + hex.EncodeToString(s[:12]) + `"`
}

// etagMatch reports whether If-None-Match names tag (weak or strong).
func etagMatch(inm, tag string) bool {
	for _, t := range strings.Split(inm, ",") {
		t = strings.TrimPrefix(strings.TrimSpace(t), "W/")
		if t == tag || t == "*" {
			return true
		}
	}
	return false
}

// serveETag runs n and sends its answer with an ETag, or 304 when the
// browser already has that answer. Only 200 answers get a tag.
func serveETag(n http.Handler, w http.ResponseWriter, r *http.Request) {
	bw := &bufWriter{hd: w.Header(), code: http.StatusOK}
	n.ServeHTTP(bw, r)
	if bw.code != http.StatusOK {
		w.WriteHeader(bw.code)
		w.Write(bw.buf.Bytes())
		return
	}
	tag := etagOf(bw.buf.Bytes())
	hd := w.Header()
	hd.Set("ETag", tag)
	hd.Set("Cache-Control", "private, no-cache")
	hd.Add("Vary", "Cookie")
	hd.Add("Vary", "Authorization")
	if etagMatch(r.Header.Get("If-None-Match"), tag) {
		hd.Del("Content-Type")
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write(bw.buf.Bytes())
}

// shell assets: content hashes, worked out once from the embedded files
type webAssets struct {
	once  sync.Once
	tags  map[string]string // path -> ETag
	ver   map[string]string // app.js, style.css, theme.js -> short hash
	index []byte            // index.html with ?v= on the shell files
	itag  string
}

var fingerprinted = []string{"app.js", "style.css", "theme.js"}

func (a *webAssets) load(fsys fs.FS) {
	a.once.Do(func() {
		a.tags, a.ver = map[string]string{}, map[string]string{}
		fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if b, err := fs.ReadFile(fsys, p); err == nil {
				a.tags[p] = etagOf(b)
			}
			return nil
		})
		for _, f := range fingerprinted {
			if t, ok := a.tags[f]; ok {
				a.ver[f] = strings.Trim(t, `"`)[:10]
			}
		}
		if b, err := fs.ReadFile(fsys, "index.html"); err == nil {
			s := string(b)
			for _, f := range fingerprinted {
				if v := a.ver[f]; v != "" {
					s = strings.ReplaceAll(s, `"/`+f+`"`, `"/`+f+`?v=`+v+`"`)
				}
			}
			a.index = []byte(s)
			a.itag = etagOf(a.index)
		}
	})
}

// serveStatic sends one embedded file with the caching rules above.
func (a *webAssets) serveStatic(w http.ResponseWriter, r *http.Request, fsys fs.FS, p string, next http.Handler) {
	a.load(fsys)
	hd := w.Header()
	if p == "index.html" && a.index != nil {
		hd.Set("Cache-Control", "no-cache")
		hd.Set("ETag", a.itag)
		hd.Set("Content-Type", "text/html; charset=utf-8")
		http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(a.index))
		return
	}
	switch {
	case a.ver[p] != "" && r.URL.Query().Get("v") == a.ver[p]:
		hd.Set("Cache-Control", "public, max-age=31536000, immutable")
	case strings.HasPrefix(p, "fonts/") || strings.HasPrefix(p, "brand/"):
		hd.Set("Cache-Control", "public, max-age=604800")
	default:
		hd.Set("Cache-Control", "no-cache")
	}
	if t := a.tags[p]; t != "" {
		hd.Set("ETag", t)
	}
	next.ServeHTTP(w, r)
}
