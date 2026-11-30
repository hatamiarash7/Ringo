// Package session prepares interactive system OpenSSH commands.
package session

import (
	_ "embed"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"time"
)

//go:embed connect.sh
var helper string

var ringHost = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.ring\.nlnog\.net$`)

type Session struct {
	Key, User string
	Forward   bool
	dir       string
	agent     *exec.Cmd
}

// Close releases just this Ringo process's agent, never an inherited agent.
func (s *Session) Close() {
	if s.agent != nil {
		_ = s.agent.Process.Kill()
		_ = s.agent.Wait()
		s.agent = nil
	}
	if s.dir != "" {
		_ = os.RemoveAll(s.dir)
		s.dir = ""
	}
}

func (s *Session) socket() (string, error) {
	if s.dir != "" {
		sock := filepath.Join(s.dir, "agent")
		if agentReady(sock) {
			return sock, nil
		}
		s.Close()
	}
	dir, err := os.MkdirTemp("", "ringo-")
	if err != nil {
		return "", err
	}
	s.dir = dir
	sock := filepath.Join(dir, "agent")
	cmd := exec.Command("ssh-agent", "-D", "-a", sock)
	if err := cmd.Start(); err != nil {
		s.Close()
		return "", err
	}
	s.agent = cmd
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if agentReady(sock) {
			return sock, nil
		}
		time.Sleep(15 * time.Millisecond)
	}
	s.Close()
	return "", errors.New("could not start the dedicated ssh-agent (check TMPDIR and ssh-agent)")
}

func agentReady(socket string) bool {
	conn, err := net.DialTimeout("unix", socket, 50*time.Millisecond)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func (s *Session) Command(host, family string) (*exec.Cmd, error) {
	if !ringHost.MatchString(host) {
		return nil, fmt.Errorf("invalid RING hostname %q", host)
	}
	if runtime.GOOS == "windows" && s.Forward {
		return nil, errors.New("isolated agent forwarding requires Linux, macOS, or WSL; restart without --forward-agent for native SSH")
	}
	key, err := filepath.Abs(s.Key)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(key)
	if err != nil {
		return nil, fmt.Errorf("SSH key: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("--key must name a private key file")
	}
	args := []string{"-o", "IdentitiesOnly=yes", "-o", "AddKeysToAgent=no", "-i", key}
	if s.User != "" {
		args = append(args, "-l", s.User)
	}
	switch family {
	case "IPv4":
		args = append(args, "-4")
	case "IPv6":
		args = append(args, "-6")
	case "Auto":
	default:
		return nil, errors.New("unknown SSH address family")
	}
	forward := "-a"
	if s.Forward {
		forward = "-A"
	}
	args = append(args, forward)
	if runtime.GOOS == "windows" {
		return exec.Command("ssh", append(args, "-o", "IdentityAgent=none", "--", host)...), nil
	}
	sock, err := s.socket()
	if err != nil {
		return nil, err
	}
	// All dynamic values are positional arguments, never shell program text.
	shellArgs := []string{"-c", helper, "ringo-connect", sock, key}
	shellArgs = append(shellArgs, args...)
	shellArgs = append(shellArgs, "-o", "IdentityAgent=SSH_AUTH_SOCK", "--", host)
	return exec.Command("sh", shellArgs...), nil
}
