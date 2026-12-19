package hub

import (
	"bytes"
	"errors"
	"image"
	_ "image/gif" // decoders for the logo check
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"

	"github.com/RamizMohammad/dockup/internal/store"
)

// Project logos: an admin can give a project its own icon. The browser
// shrinks pictures to a 256 px PNG before upload; SVG is kept as drawn. The
// file sits beside state.json (logos/), never inside it, and the project only
// records its hash and type.

const (
	logoMax    = 512 << 10 // bytes after the browser's resize
	logoMaxDim = 4096
)

var (
	// SVG is served sandboxed with scripts off, and these are refused anyway:
	// scripts, event handlers, embedded HTML, entities and javascript: links.
	reSVGBad  = regexp.MustCompile(`(?i)<\s*script|<\s*foreignobject|<!\s*entity|<!\s*doctype[^>]*\[|javascript\s*:|data\s*:\s*text/html|\son[a-z]+\s*=|<\s*(iframe|embed|object|use|image)\b[^>]*\b(xlink:)?href\s*=\s*["']?\s*(https?:|//)`)
	reSVGHead = regexp.MustCompile(`(?is)^(<\?xml[^>]*\?>\s*)?((<!--.*?-->|<!doctype[^>\[]*>)\s*)*<svg[\s>]`)
)

// sniffLogo returns the content type of an accepted logo.
func sniffLogo(b []byte) (string, error) {
	if len(b) == 0 {
		return "", errors.New("the file is empty")
	}
	switch {
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")), bytes.HasPrefix(b, []byte("\xff\xd8\xff")),
		bytes.HasPrefix(b, []byte("GIF87a")), bytes.HasPrefix(b, []byte("GIF89a")):
		cfg, kind, err := image.DecodeConfig(bytes.NewReader(b))
		if err != nil {
			return "", errors.New("the picture could not be read")
		}
		if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > logoMaxDim || cfg.Height > logoMaxDim {
			return "", errors.New("the picture is larger than 4096 × 4096 pixels")
		}
		return "image/" + kind, nil
	case len(b) > 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP":
		return "image/webp", nil
	}
	t := bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	if reSVGHead.Match(bytes.TrimSpace(t)) {
		if reSVGBad.Match(t) {
			return "", errors.New("this SVG has scripts, links or embedded content: export a plain SVG or use a PNG")
		}
		return "image/svg+xml", nil
	}
	return "", errors.New("use a PNG, JPEG, GIF, WebP or SVG file")
}

func (h *Hub) putLogo(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, logoMax+1))
	if err != nil || len(b) > logoMax {
		fail(w, 413, "the logo is larger than 512 KB")
		return
	}
	kind, err := sniffLogo(b)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	var name string
	h.db.View(func(s *store.State) {
		if p := h.projectByID(s, id); p != nil {
			name = p.Name
		}
	})
	if name == "" {
		fail(w, 404, "not found")
		return
	}
	path := h.db.LogoPath(id)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o640); err != nil {
		fail(w, 500, "could not store the logo")
		return
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		fail(w, 500, "could not store the logo")
		return
	}
	ver := store.Hash(string(b))[:12]
	found := false
	h.db.Update(func(s *store.State) {
		if p := h.projectByID(s, id); p != nil {
			p.Logo, p.LogoType, found = ver, kind, true
		}
	})
	if !found { // deleted while uploading
		os.Remove(path)
		fail(w, 404, "not found")
		return
	}
	h.audit(r, u.Login, "project.logo", name)
	writeJSON(w, 200, map[string]string{"logo": ver, "logoType": kind})
}

func (h *Hub) deleteLogo(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	var name string
	h.db.Update(func(s *store.State) {
		if p := h.projectByID(s, id); p != nil {
			name, p.Logo, p.LogoType = p.Name, "", ""
		}
	})
	if name == "" {
		fail(w, 404, "not found")
		return
	}
	os.Remove(h.db.LogoPath(id))
	h.audit(r, u.Login, "project.logo.remove", name)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (h *Hub) getLogo(w http.ResponseWriter, r *http.Request, u *store.User) {
	id := r.PathValue("id")
	var ver, kind string
	h.db.View(func(s *store.State) {
		if p := h.projectByID(s, id); p != nil {
			ver, kind = p.Logo, p.LogoType
		}
	})
	if ver == "" {
		fail(w, 404, "no logo")
		return
	}
	b, err := os.ReadFile(h.db.LogoPath(id))
	if err != nil {
		fail(w, 404, "no logo")
		return
	}
	if _, err := sniffLogo(b); err != nil { // never serve a file that would not pass upload
		fail(w, 404, "no logo")
		return
	}
	hd := w.Header()
	hd.Set("ETag", `"`+ver+`"`)
	if r.URL.Query().Get("v") == ver {
		hd.Set("Cache-Control", "private, max-age=31536000, immutable")
	} else {
		hd.Set("Cache-Control", "private, no-cache")
	}
	if r.Header.Get("If-None-Match") == `"`+ver+`"` {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	hd.Set("Content-Type", kind)
	hd.Set("Content-Length", strconv.Itoa(len(b)))
	// opened on its own, an SVG still runs nothing and loads nothing
	hd.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	hd.Set("Content-Disposition", "inline")
	w.Write(b)
}
