package backup

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	a, err := NewArchive(&buf, "correct horse battery", Manifest{Version: "v5.5", Host: "old"})
	if err != nil {
		t.Fatal(err)
	}
	big := strings.Repeat("x", 3*chunkSize+17) // spans several chunks
	if err := a.AddBytes(NameState, []byte(`{"users":[]}`)); err != nil {
		t.Fatal(err)
	}
	if err := a.AddBytes("logs/big.log", []byte(big)); err != nil {
		t.Fatal(err)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	raw := buf.Bytes()

	dir := t.TempDir()
	m, err := Extract(bytes.NewReader(raw), "correct horse battery", dir, 1<<30)
	if err != nil {
		t.Fatal(err)
	}
	if m.Host != "old" || len(m.Files) != 2 {
		t.Fatalf("manifest: %+v", m)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "logs", "big.log")); string(b) != big {
		t.Fatal("big file changed")
	}

	if _, err := Extract(bytes.NewReader(raw), "wrong passphrase!!", t.TempDir(), 1<<30); !errors.Is(err, ErrPassphrase) {
		t.Fatalf("wrong passphrase: %v", err)
	}
	if _, err := Extract(bytes.NewReader(raw[:len(raw)-40]), "correct horse battery", t.TempDir(), 1<<30); err == nil {
		t.Fatal("a cut file was accepted")
	}
	bad := append([]byte(nil), raw...)
	bad[len(bad)/2] ^= 1
	if _, err := Extract(bytes.NewReader(bad), "correct horse battery", t.TempDir(), 1<<30); err == nil {
		t.Fatal("a changed file was accepted")
	}
}

func TestNames(t *testing.T) {
	for _, n := range []string{"/etc/passwd", "../x", "a/../../x", "", "a//b"} {
		if validName(n) {
			t.Errorf("%q accepted", n)
		}
	}
	if !validName("files/abc/opt/stacks/app/.env") {
		t.Error("server file refused")
	}
}
