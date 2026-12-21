package agent

// Server files: the hub asks for the env files, required files and
// path-mode folders its projects use here (for a backup), and sends them
// back after the server moved to another machine.

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/runner"
)

// long is for transfers that can take minutes.
var long = &http.Client{Timeout: 30 * time.Minute}

func (a *Agent) send(req *http.Request) error {
	req.Header.Set("Authorization", "Bearer "+a.Token)
	resp, err := long.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("hub answered %d", resp.StatusCode)
	}
	return nil
}

// pack packs the paths and uploads them to the hub.
func (a *Agent) pack(id string, paths []runner.PackPath) {
	fail := func(err error) {
		log.Printf("agent: packing server files failed: %v", err)
		req, _ := http.NewRequest("POST", a.hub()+"/api/agent/files/"+id, nil)
		req.Header.Set("X-Pack-Error", err.Error())
		a.send(req)
	}
	tmp, err := os.CreateTemp("", "dockup-pack-*.tar")
	if err != nil {
		fail(err)
		return
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	rep, err := runner.PackFiles(tmp, paths)
	if err != nil {
		fail(err)
		return
	}
	tmp.Seek(0, 0)
	b, _ := json.Marshal(rep)
	req, err := http.NewRequest("POST", a.hub()+"/api/agent/files/"+id, tmp)
	if err != nil {
		fail(err)
		return
	}
	req.Header.Set("Content-Type", "application/x-tar")
	req.Header.Set("X-Pack-Report", base64.StdEncoding.EncodeToString(b))
	if err := a.send(req); err != nil {
		log.Printf("agent: sending server files failed: %v", err)
		return
	}
	log.Printf("agent: sent %d server files (%d KB) to the hub", rep.Count, rep.Bytes>>10)
}

// machineID is this machine's random ID, kept in the data folder. A new
// machine running the same token is how the hub sees that a server moved.
func (a *Agent) machineID() string {
	p := filepath.Join(a.DataDir, "machine-id")
	if b, err := os.ReadFile(p); err == nil && len(strings.TrimSpace(string(b))) >= 16 {
		return strings.TrimSpace(string(b))
	}
	raw := make([]byte, 16)
	rand.Read(raw)
	id := hex.EncodeToString(raw)
	os.MkdirAll(a.DataDir, 0o750)
	os.WriteFile(p, []byte(id+"\n"), 0o600)
	return id
}

// unpack fetches the server files the hub kept for this server and writes
// them to the same paths here, leaving files that already exist alone.
func (a *Agent) unpack(ctx context.Context) {
	report := func(rep runner.WriteReport, err error) {
		in := map[string]any{"report": rep}
		if err != nil {
			in["error"] = err.Error()
			log.Printf("agent: writing saved server files failed: %v", err)
		} else {
			log.Printf("agent: wrote %d saved server files (%d already here, %d left as they were)", len(rep.Written), rep.Same, len(rep.Kept))
		}
		b, _ := json.Marshal(in)
		req, _ := http.NewRequest("POST", a.hub()+"/api/agent/serverfiles/report", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		a.send(req)
	}
	req, err := http.NewRequestWithContext(ctx, "GET", a.hub()+"/api/agent/serverfiles", nil)
	if err != nil {
		report(runner.WriteReport{}, err)
		return
	}
	req.Header.Set("Authorization", "Bearer "+a.Token)
	resp, err := long.Do(req)
	if err != nil {
		report(runner.WriteReport{}, err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		report(runner.WriteReport{}, fmt.Errorf("hub answered %d", resp.StatusCode))
		return
	}
	rep, err := runner.WriteFiles(ctx, resp.Body)
	report(rep, err)
}
