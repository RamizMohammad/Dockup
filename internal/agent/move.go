package agent

// Following a hub that moved: the old hub tells its agents the new address
// over their authenticated connection, with a nonce and the proof the new
// hub must give for it. Only a restored copy of the old hub holds the key
// that makes that proof, so the agent token never goes to another server.

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/envx"
)

type moveMsg struct {
	URL   string `json:"url"`
	ID    string `json:"id"`
	Nonce string `json:"nonce"`
	Proof string `json:"proof"`
}

// hubFile is where an agent keeps the address of a hub that moved. It wins
// over DOCKUP_HUB, so the agent keeps following after a restart.
func hubFile(dataDir string) string { return filepath.Join(dataDir, "hub.json") }

// SavedHub is the hub address saved in the data folder, or "".
func SavedHub(dataDir string) string {
	b, err := os.ReadFile(hubFile(dataDir))
	if err != nil {
		return ""
	}
	var v struct{ URL string }
	if json.Unmarshal(b, &v) != nil {
		return ""
	}
	return strings.TrimRight(v.URL, "/")
}

// SetHub saves a hub address in the data folder (dockup agent set-hub).
func SetHub(dataDir, raw string) error {
	u, err := CheckHubURL(raw)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dataDir, 0o750); err != nil {
		return err
	}
	b, _ := json.Marshal(map[string]any{"url": u, "set": time.Now()})
	return os.WriteFile(hubFile(dataDir), b, 0o600)
}

// CheckHubURL checks a hub address: https, or http only to this machine, a
// Tailscale address, or with DOCKUP_ALLOW_INSECURE=1.
func CheckHubURL(raw string) (string, error) {
	raw = strings.TrimRight(strings.TrimSpace(raw), "/")
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", errors.New("the hub address must be an http:// or https:// URL")
	}
	if u.Scheme == "http" && !Loopback(u.Hostname()) && !envx.AllowInsecure() {
		return "", errors.New("the hub address uses plain http://: use https://, or set DOCKUP_ALLOW_INSECURE=1 on a closed network")
	}
	return raw, nil
}

// Loopback reports whether host is this machine or a Tailscale address,
// where plain http:// never crosses the network unencrypted.
func Loopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	_, tailnet, _ := net.ParseCIDR("100.64.0.0/10")
	return ip.IsLoopback() || tailnet.Contains(ip)
}

// follow moves the agent to the hub's new address once that hub proves it
// is the restored copy, and once no build is running here.
func (a *Agent) follow(ctx context.Context, m moveMsg) {
	a.mu.Lock()
	if a.moving {
		a.mu.Unlock()
		return
	}
	a.moving = true
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.moving = false
		a.mu.Unlock()
	}()
	to, err := CheckHubURL(m.URL)
	if err != nil {
		log.Printf("agent: not following the hub: %v", err)
		return
	}
	if to == a.hub() {
		return
	}
	if err := checkProof(ctx, to, m); err != nil {
		log.Printf("agent: not following the hub to %s: %v", to, err)
		return
	}
	// builds report to the hub that started them: let them finish first
	for i := 0; ; i++ {
		a.mu.Lock()
		n := len(a.cancel)
		a.mu.Unlock()
		if n == 0 {
			break
		}
		if i == 0 {
			log.Printf("agent: the hub moved to %s; switching once %d build(s) here finish", to, n)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(10 * time.Second):
		}
	}
	if err := SetHub(a.DataDir, to); err != nil {
		log.Printf("agent: could not save the new hub address: %v", err)
	}
	a.mu.Lock()
	from := a.Hub
	a.Hub = to
	drop := a.drop
	a.mu.Unlock()
	log.Printf("agent: the hub moved from %s to %s; reconnecting there", from, to)
	if drop != nil {
		drop()
	}
}

func checkProof(ctx context.Context, to string, m moveMsg) error {
	cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(cctx, "GET", to+"/api/instance/proof?nonce="+url.QueryEscape(m.Nonce), nil)
	resp, err := http.DefaultClient.Do(req) // no token: it only goes to a hub that proved itself
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var got struct{ ID, Proof string }
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&got) != nil {
		return fmt.Errorf("it did not answer like a Dockup hub (%d)", resp.StatusCode)
	}
	if got.ID != m.ID || subtle.ConstantTimeCompare([]byte(got.Proof), []byte(m.Proof)) != 1 {
		return errors.New("it is not a restored copy of this agent's hub")
	}
	return nil
}
