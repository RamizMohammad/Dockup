package gitsync

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// DriveKey is how Dockup signs in to Google Drive: a service account key
// (its JSON file), or an OAuth client with a refresh token for a person's
// own Drive.
type DriveKey struct {
	// service account
	Type        string `json:"type,omitempty"` // service_account
	ClientEmail string `json:"client_email,omitempty"`
	PrivateKey  string `json:"private_key,omitempty"`
	TokenURI    string `json:"token_uri,omitempty"`
	// OAuth
	ClientID     string `json:"client_id,omitempty"`
	ClientSecret string `json:"client_secret,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
}

const (
	driveScope     = "https://www.googleapis.com/auth/drive"
	googleToken    = "https://oauth2.googleapis.com/token"
	driveAPI       = "https://www.googleapis.com/drive/v3"
	driveUploadAPI = "https://www.googleapis.com/upload/drive/v3"
)

// ParseDriveKey reads a service account JSON file, or the three OAuth
// values as JSON, and checks that what is needed is there.
func ParseDriveKey(raw string) (DriveKey, error) {
	var k DriveKey
	if err := json.Unmarshal([]byte(raw), &k); err != nil {
		return k, errors.New("that is not JSON: paste the service account key file, or fill in the OAuth fields")
	}
	if k.Type == "service_account" || k.PrivateKey != "" {
		if k.ClientEmail == "" || !strings.Contains(k.PrivateKey, "PRIVATE KEY") {
			return k, errors.New("the service account key needs client_email and private_key")
		}
		if _, err := k.rsaKey(); err != nil {
			return k, err
		}
		k.Type, k.ClientID, k.ClientSecret, k.RefreshToken = "service_account", "", "", ""
		k.TokenURI = googleToken // the signed assertion only ever goes to Google
		return k, nil
	}
	if k.ClientID == "" || k.ClientSecret == "" || k.RefreshToken == "" {
		return k, errors.New("enter the OAuth client ID, client secret and refresh token")
	}
	k.Type = "oauth"
	return k, nil
}

// Account is the non-secret name of the key, for lists.
func (k DriveKey) Account() string {
	if k.Type == "service_account" {
		return k.ClientEmail
	}
	id := k.ClientID
	if i := strings.Index(id, "-"); i > 0 {
		id = id[:i]
	}
	return "OAuth client " + id
}

func (k DriveKey) rsaKey() (*rsa.PrivateKey, error) {
	blk, _ := pem.Decode([]byte(k.PrivateKey))
	if blk == nil {
		return nil, errors.New("the service account's private_key is not PEM")
	}
	if pk, err := x509.ParsePKCS8PrivateKey(blk.Bytes); err == nil {
		if rk, ok := pk.(*rsa.PrivateKey); ok {
			return rk, nil
		}
		return nil, errors.New("the service account's private_key is not RSA")
	}
	if rk, err := x509.ParsePKCS1PrivateKey(blk.Bytes); err == nil {
		return rk, nil
	}
	return nil, errors.New("cannot read the service account's private_key")
}

// Drive uploads into one folder of Google Drive (a My Drive folder or a
// shared drive folder).
type Drive struct {
	Key    DriveKey
	Folder string // folder ID, from the folder's address: drive.google.com/drive/folders/<ID>
	token  string
	exp    time.Time
}

// CheckFolder validates a folder ID.
func CheckFolder(id string) error {
	if id == "" {
		return errors.New("enter the Drive folder ID")
	}
	for _, c := range id {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return errors.New("the folder ID is the last part of the folder's address, like 1AbC…xyz")
		}
	}
	return nil
}

func (d *Drive) auth(ctx context.Context) (string, error) {
	if d.token != "" && time.Now().Before(d.exp) {
		return d.token, nil
	}
	form := url.Values{}
	tokenURL := googleToken
	if d.Key.Type == "service_account" {
		rk, err := d.Key.rsaKey()
		if err != nil {
			return "", err
		}
		tokenURL = d.Key.TokenURI
		now := time.Now()
		enc := base64.RawURLEncoding.EncodeToString
		head, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
		claims, _ := json.Marshal(map[string]any{"iss": d.Key.ClientEmail, "scope": driveScope, "aud": tokenURL,
			"iat": now.Add(-30 * time.Second).Unix(), "exp": now.Add(50 * time.Minute).Unix()})
		msg := enc(head) + "." + enc(claims)
		sum := sha256.Sum256([]byte(msg))
		sig, err := rsa.SignPKCS1v15(rand.Reader, rk, crypto.SHA256, sum[:])
		if err != nil {
			return "", err
		}
		form.Set("grant_type", "urn:ietf:params:oauth:grant-type:jwt-bearer")
		form.Set("assertion", msg+"."+enc(sig))
	} else {
		form.Set("grant_type", "refresh_token")
		form.Set("client_id", d.Key.ClientID)
		form.Set("client_secret", d.Key.ClientSecret)
		form.Set("refresh_token", d.Key.RefreshToken)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := httpc.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var out struct {
		Token   string `json:"access_token"`
		Expires int    `json:"expires_in"`
		Error   string `json:"error"`
		Desc    string `json:"error_description"`
	}
	json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&out)
	if resp.StatusCode >= 300 || out.Token == "" {
		msg := strings.TrimSpace(out.Error + " " + out.Desc)
		if msg == "" {
			msg = resp.Status
		}
		if out.Error == "invalid_grant" && d.Key.Type != "service_account" {
			msg += " (the refresh token was revoked or expired: make a new one)"
		}
		return "", fmt.Errorf("Google sign-in failed: %s", msg)
	}
	if out.Expires <= 0 {
		out.Expires = 3600
	}
	d.token, d.exp = out.Token, time.Now().Add(time.Duration(out.Expires-60)*time.Second)
	return d.token, nil
}

func driveErr(resp *http.Response) error {
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	var e struct {
		Error struct {
			Message string `json:"message"`
			Errors  []struct {
				Reason string `json:"reason"`
			} `json:"errors"`
		} `json:"error"`
	}
	json.Unmarshal(b, &e)
	msg := e.Error.Message
	if msg == "" {
		msg = resp.Status
	}
	for _, x := range e.Error.Errors {
		if x.Reason == "storageQuotaExceeded" {
			msg += " (a service account has no Drive space of its own: use a folder in a shared drive and add the service account to it, or use an OAuth refresh token)"
		}
	}
	if resp.StatusCode == 404 {
		msg += " (share the folder with the account, or check the folder ID)"
	}
	return fmt.Errorf("Google Drive answered %d: %s", resp.StatusCode, msg)
}

func (d *Drive) call(ctx context.Context, method, u string, body io.Reader, hdr map[string]string) (*http.Response, error) {
	tok, err := d.auth(ctx)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	return httpc.Do(req)
}

// Probe reads the folder, which proves the key and that it can see it.
func (d *Drive) Probe(ctx context.Context) error {
	resp, err := d.call(ctx, "GET", driveAPI+"/files/"+url.PathEscape(d.Folder)+"?fields=id,name,mimeType,capabilities/canAddChildren&supportsAllDrives=true", nil, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return driveErr(resp)
	}
	var f struct {
		Mime string `json:"mimeType"`
		Caps struct {
			Add bool `json:"canAddChildren"`
		} `json:"capabilities"`
	}
	json.NewDecoder(resp.Body).Decode(&f)
	if f.Mime != "application/vnd.google-apps.folder" {
		return errors.New("that ID is a file, not a folder")
	}
	if !f.Caps.Add {
		return errors.New("the account can see the folder but not add files to it: give it Editor (or Content manager) access")
	}
	return nil
}

// Put uploads the file at path into the folder as name and returns its ID.
func (d *Drive) Put(ctx context.Context, name, path, contentType string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return "", err
	}
	meta, _ := json.Marshal(map[string]any{"name": name, "parents": []string{d.Folder}})
	resp, err := d.call(ctx, "POST", driveUploadAPI+"/files?uploadType=resumable&supportsAllDrives=true&fields=id", bytes.NewReader(meta), map[string]string{
		"Content-Type": "application/json; charset=UTF-8", "X-Upload-Content-Type": contentType, "X-Upload-Content-Length": fmt.Sprint(fi.Size())})
	if err != nil {
		return "", err
	}
	loc := resp.Header.Get("Location")
	if resp.StatusCode >= 300 {
		defer resp.Body.Close()
		return "", driveErr(resp)
	}
	resp.Body.Close()
	if !strings.HasPrefix(loc, "https://www.googleapis.com/") {
		return "", errors.New("Google Drive did not start the upload")
	}
	req, err := http.NewRequestWithContext(ctx, "PUT", loc, f)
	if err != nil {
		return "", err
	}
	req.ContentLength = fi.Size()
	req.Header.Set("Content-Type", contentType)
	resp, err = httpc.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "", driveErr(resp)
	}
	var out struct {
		ID string `json:"id"`
	}
	json.NewDecoder(resp.Body).Decode(&out)
	if out.ID == "" {
		return "", errors.New("Google Drive returned no file ID")
	}
	return out.ID, nil
}

// Delete moves a file Dockup uploaded to the trash. A file that is already
// gone is not an error.
func (d *Drive) Delete(ctx context.Context, id string) error {
	resp, err := d.call(ctx, "PATCH", driveAPI+"/files/"+url.PathEscape(id)+"?supportsAllDrives=true", strings.NewReader(`{"trashed":true}`),
		map[string]string{"Content-Type": "application/json"})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 && resp.StatusCode != 404 {
		return driveErr(resp)
	}
	return nil
}

// Sub finds the folder at path (one or more names joined by /) under the
// folder, making each one that is missing, and returns the last one's ID.
// An empty path is the folder itself.
func (d *Drive) Sub(ctx context.Context, path string) (string, error) {
	parent := d.Folder
	for _, name := range strings.Split(strings.Trim(path, "/"), "/") {
		if name == "" {
			continue
		}
		q := "name = '" + strings.ReplaceAll(strings.ReplaceAll(name, `\`, `\\`), "'", `\'`) + "' and '" + parent +
			"' in parents and mimeType = 'application/vnd.google-apps.folder' and trashed = false"
		resp, err := d.call(ctx, "GET", driveAPI+"/files?q="+url.QueryEscape(q)+"&fields=files(id)&pageSize=1&supportsAllDrives=true&includeItemsFromAllDrives=true", nil, nil)
		if err != nil {
			return "", err
		}
		var found struct {
			Files []struct {
				ID string `json:"id"`
			} `json:"files"`
		}
		if resp.StatusCode >= 300 {
			err = driveErr(resp)
			resp.Body.Close()
			return "", err
		}
		json.NewDecoder(resp.Body).Decode(&found)
		resp.Body.Close()
		if len(found.Files) > 0 && found.Files[0].ID != "" {
			parent = found.Files[0].ID
			continue
		}
		meta, _ := json.Marshal(map[string]any{"name": name, "parents": []string{parent}, "mimeType": "application/vnd.google-apps.folder"})
		resp, err = d.call(ctx, "POST", driveAPI+"/files?supportsAllDrives=true&fields=id", bytes.NewReader(meta), map[string]string{"Content-Type": "application/json; charset=UTF-8"})
		if err != nil {
			return "", err
		}
		if resp.StatusCode >= 300 {
			err = driveErr(resp)
			resp.Body.Close()
			return "", err
		}
		var made struct {
			ID string `json:"id"`
		}
		json.NewDecoder(resp.Body).Decode(&made)
		resp.Body.Close()
		if made.ID == "" {
			return "", errors.New("Google Drive made no folder " + name)
		}
		parent = made.ID
	}
	return parent, nil
}
