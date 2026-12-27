package hub

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/gitsync"
	"github.com/RamizMohammad/dockup/internal/store"
)

// storageCred fills an s3 or gdrive credential: where it connects (kept in
// the clear) and its keys (sealed). On an update, keys nil keeps the saved
// ones.
func (h *Hub) storageCred(b credInput, c, prev *store.Credential) error {
	in := b.Storage
	if in == nil {
		in = &storageInput{}
	}
	st := &store.Storage{}
	if prev != nil && prev.Storage != nil {
		cp := *prev.Storage
		st = &cp
	}
	if b.Kind == "s3" {
		st.Endpoint = strings.TrimRight(strings.TrimSpace(in.Endpoint), "/")
		st.Region = strings.TrimSpace(in.Region)
		if err := gitsync.CheckS3(gitsync.S3{Endpoint: st.Endpoint, Bucket: "x"}); err != nil {
			return err
		}
		if len(st.Region) > 40 || strings.ContainsAny(st.Region, " /") {
			return errors.New("the region looks wrong: like us-east-1, or auto for Cloudflare R2")
		}
	}
	c.Storage = st
	if in.Keys == nil {
		if prev == nil {
			return errors.New("enter the keys")
		}
		return nil
	}
	k := *in.Keys
	switch b.Kind {
	case "s3":
		k.AccessKey, k.SecretKey = strings.TrimSpace(k.AccessKey), strings.TrimSpace(k.SecretKey)
		if k.AccessKey == "" || k.SecretKey == "" {
			return errors.New("enter the access key ID and the secret access key")
		}
		raw, _ := json.Marshal(storageKeys{AccessKey: k.AccessKey, SecretKey: k.SecretKey})
		c.Enc = h.db.Seal(string(raw))
		st.Account, st.Mode = k.AccessKey, ""
		c.Hint = maskID(k.AccessKey)
	case "gdrive":
		raw := strings.TrimSpace(k.ServiceJSON)
		if raw == "" {
			js, _ := json.Marshal(gitsync.DriveKey{ClientID: strings.TrimSpace(k.ClientID), ClientSecret: strings.TrimSpace(k.ClientSecret),
				RefreshToken: strings.TrimSpace(k.RefreshToken)})
			raw = string(js)
		}
		key, err := gitsync.ParseDriveKey(raw)
		if err != nil {
			return err
		}
		js, _ := json.Marshal(key)
		c.Enc = h.db.Seal(string(js))
		st.Account, st.Mode, st.Endpoint, st.Region = key.Account(), key.Type, "", ""
		c.Hint = key.Account()
	}
	return nil
}

// maskID shows the start and end of an access key ID.
func maskID(v string) string {
	if len(v) <= 8 {
		return v
	}
	return v[:4] + "…" + v[len(v)-4:]
}

// POST /api/credentials/probe: reach storage with a credential, saved or
// not, before a sync uses it.
func (h *Hub) probeStorage(w http.ResponseWriter, r *http.Request, u *store.User) {
	var in struct {
		credInput
		Bucket string `json:"bucket"`
		Folder string `json:"folder"`
	}
	if err := readJSON(r, &in); err != nil || !store.StorageKinds[in.Kind] {
		fail(w, 400, "only storage credentials can be checked here")
		return
	}
	var prev *store.Credential
	if in.ID != "" {
		h.db.View(func(s *store.State) {
			if c := credByID(s, in.ID); c != nil && c.Kind == in.Kind {
				cc := *c
				prev = &cc
			}
		})
	}
	c := &store.Credential{Kind: in.Kind}
	if prev != nil {
		cc := *prev
		c = &cc
	}
	if in.Storage != nil || prev == nil {
		if err := h.storageCred(in.credInput, c, prev); err != nil {
			fail(w, 400, err.Error())
			return
		}
	}
	raw, err := h.db.Open(c.Enc)
	if err != nil {
		fail(w, 400, "cannot decrypt the credential")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	switch in.Kind {
	case "s3":
		var k storageKeys
		json.Unmarshal([]byte(raw), &k)
		s3 := gitsync.S3{Endpoint: c.Storage.Endpoint, Region: c.Storage.Region, Bucket: strings.TrimSpace(in.Bucket), AccessKey: k.AccessKey, SecretKey: k.SecretKey}
		if err := gitsync.CheckS3(s3); err != nil {
			fail(w, 400, err.Error())
			return
		}
		err = s3.Probe(ctx)
	case "gdrive":
		key, kerr := gitsync.ParseDriveKey(raw)
		if kerr != nil {
			fail(w, 400, kerr.Error())
			return
		}
		folder := driveFolderID(in.Folder)
		if err := gitsync.CheckFolder(folder); err != nil {
			fail(w, 400, err.Error())
			return
		}
		err = (&gitsync.Drive{Key: key, Folder: folder}).Probe(ctx)
	}
	h.audit(r, u.Login, "credential.probe", in.Name)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
