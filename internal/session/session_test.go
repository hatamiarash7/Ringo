package session

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestSessionHandoff(t *testing.T) {
	dir := t.TempDir()
	key := filepath.Join(dir, "key with spaces")
	if err := os.WriteFile(key, []byte("test only"), 0600); err != nil {
		t.Fatal(err)
	}
	s := Session{Key: key, User: "alice"}
	defer s.Close()
	const host = "test01.ring.nlnog.net"
	if _, err := s.Command("wrongring.nlnog.net", "Auto"); err == nil {
		t.Fatal("unexpected host accepted")
	}
	if runtime.GOOS == "windows" {
		cmd, err := s.Command(host, "IPv4")
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(cmd.Args, "-4") || !slices.Contains(cmd.Args, "IdentityAgent=none") || !slices.Contains(cmd.Args, "-a") {
			t.Fatal(cmd.Args)
		}
		s.Forward = true
		if _, err := s.Command(host, "Auto"); err == nil {
			t.Fatal("native Windows accepted forwarding")
		}
		return
	}
	if _, err := exec.LookPath("ssh-agent"); err != nil {
		t.Skip("ssh-agent not installed")
	}
	for name, script := range map[string]string{"ssh-add": `test "$1" != -l && test "$1" = "$TEST_KEY"`, "ssh": `printf '%s\n' "$SSH_AUTH_SOCK" "$@"`} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+script+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("TEST_KEY", key)
	t.Setenv("SSH_AUTH_SOCK", "/unused/personal-agent")
	for _, forward := range []bool{false, true} {
		s.Forward = forward
		cmd, err := s.Command(host, "IPv6")
		if err != nil {
			t.Fatal(err)
		}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		args := strings.Split(strings.TrimSpace(string(out)), "\n")
		flag := "-a"
		if forward {
			flag = "-A"
		}
		want := []string{filepath.Join(s.dir, "agent"), "-o", "IdentitiesOnly=yes", "-o", "AddKeysToAgent=no", "-i", key, "-l", "alice", "-6", flag, "-o", "IdentityAgent=SSH_AUTH_SOCK", "--", host}
		if !slices.Equal(args, want) {
			t.Fatalf("got %q, want %q", args, want)
		}
	}
}
