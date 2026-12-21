package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/RamizMohammad/dockup/internal/backup"
	"github.com/RamizMohammad/dockup/internal/envx"
	"github.com/RamizMohammad/dockup/internal/hub"
	"github.com/RamizMohammad/dockup/internal/runner"
)

// passphrase reads the backup passphrase from a file, or asks for it.
func passphrase(file string, twice bool) (string, error) {
	if file != "" {
		b, err := os.ReadFile(file)
		if err != nil {
			return "", err
		}
		return strings.TrimRight(string(b), "\r\n"), nil
	}
	in := bufio.NewReader(os.Stdin)
	ask := func(q string) (string, error) {
		fmt.Fprint(os.Stderr, q)
		l, err := in.ReadString('\n')
		if err != nil && l == "" {
			return "", errors.New("no passphrase given (use --passphrase-file)")
		}
		return strings.TrimRight(l, "\r\n"), nil
	}
	p, err := ask("Backup passphrase (shown as you type): ")
	if err != nil || !twice {
		return p, err
	}
	p2, err := ask("Same passphrase again: ")
	if err != nil {
		return "", err
	}
	if p != p2 {
		return "", errors.New("the passphrases do not match")
	}
	return p, nil
}

func dataDir() string { return envx.Or("DATA", "./data") }

func cmdBackup(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("backup", flag.ExitOnError)
	out := fs.String("out", "", "file to write (default dockup-<host>-<date>.dockup in the current folder)")
	noHistory := fs.Bool("no-history", false, "leave out build records and the audit log")
	logs := fs.Bool("logs", false, "include build console logs")
	noFiles := fs.Bool("no-files", false, "leave out the hub server's env files, required files and path-mode folders")
	passFile := fs.String("passphrase-file", "", "read the passphrase from this file")
	plain := fs.String("plain", "", "copy the data folder unencrypted to this empty folder instead")
	fs.Parse(args)
	if *plain != "" {
		if err := hub.CopyDir(dataDir(), *plain); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "Copied %s to %s. Copy your hub env file too (DOCKUP_URL, OAuth secrets, DOCKUP_SECRET_KEY if set).\n", dataDir(), *plain)
		return nil
	}
	pass, err := passphrase(*passFile, true)
	if err != nil {
		return err
	}
	if len(pass) < backup.MinPassphrase {
		return fmt.Errorf("use a passphrase of at least %d characters", backup.MinPassphrase)
	}
	name := *out
	if name == "" {
		name = fmt.Sprintf("dockup-%s-%s.dockup", safeName(runner.HostName()), time.Now().Format("2006-01-02-1504"))
	}
	f, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	m, err := hub.BackupDir(ctx, dataDir(), f, pass, backup.Options{History: !*noHistory, Logs: *logs, ServerFiles: !*noFiles}, version)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(name)
		return err
	}
	fi, _ := os.Stat(name)
	fmt.Fprintf(os.Stderr, "Wrote %s (%d KB, %d files).\n", name, fi.Size()>>10, len(m.Files))
	for _, s := range m.Servers {
		if s.Error != "" {
			fmt.Fprintf(os.Stderr, "  %s: %s\n", s.Name, s.Error)
		}
		for _, x := range append(s.Skipped, s.Missing...) {
			fmt.Fprintf(os.Stderr, "  %s: skipped %s\n", s.Name, x)
		}
	}
	fmt.Fprintln(os.Stderr, "Keep the passphrase: without it the backup cannot be opened.")
	return nil
}

func cmdRestore(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("restore", flag.ExitOnError)
	passFile := fs.String("passphrase-file", "", "read the passphrase from this file")
	force := fs.Bool("force", false, "replace a hub that is already set up")
	fs.Parse(args)
	if fs.NArg() != 1 {
		return errors.New("usage: dockup restore FILE [--passphrase-file F] [--force]")
	}
	dir := dataDir()
	if *force {
		fmt.Fprintf(os.Stderr, "This replaces everything in %s. Type replace to go on: ", dir)
		l, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		if strings.TrimSpace(l) != "replace" {
			return errors.New("nothing was changed")
		}
	}
	pass, err := passphrase(*passFile, false)
	if err != nil {
		return err
	}
	f, err := os.Open(fs.Arg(0))
	if err != nil {
		return err
	}
	defer f.Close()
	abs, _ := filepath.Abs(dir)
	rep, err := hub.RestoreFile(ctx, f, pass, abs, version, *force)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Restored the backup of %s from %s into %s.\n", rep.Host, rep.Created.Local().Format("2 Jan 2006 15:04"), abs)
	if rep.Local != nil {
		fmt.Fprintf(os.Stderr, "Server files: %d written, %d already there, %d kept as they were.\n", len(rep.Local.Written), rep.Local.Same, len(rep.Local.Kept))
	}
	for _, w := range rep.Warnings {
		fmt.Fprintln(os.Stderr, "  "+w)
	}
	if rep.Env != "" {
		p := filepath.Join(abs, "restored.env")
		if err := os.WriteFile(p, []byte(rep.Env), 0o600); err == nil {
			fmt.Fprintf(os.Stderr, "The old hub's settings are in %s: use them in your env file, then delete it.\n", p)
		}
	}
	fmt.Fprintln(os.Stderr, "Start the hub, sign in and open Finish move: scheduled and webhook builds stay paused until then.")
	return nil
}

func safeName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "hub"
	}
	return b.String()
}
