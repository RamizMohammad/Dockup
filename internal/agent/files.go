package agent

// Server files: the hub asks for the env files, required files and
// path-mode folders its projects use here (for a backup), and sends them
// back after the server moved to another machine.

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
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
