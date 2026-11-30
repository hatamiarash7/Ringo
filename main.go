package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	tea "charm.land/bubbletea/v2"
	"github.com/hatamiarash7/Ringo/internal/browser"
	"github.com/hatamiarash7/Ringo/internal/session"
)

var version = "dev"

func run() error {
	home, homeErr := os.UserHomeDir()
	s := session.Session{}
	showVersion := flag.Bool("version", false, "print the build version and exit")
	flag.StringVar(&s.Key, "key", filepath.Join(home, ".ssh", "nlnog"), "private key file for RING connections")
	flag.StringVar(&s.User, "user", "", "assigned RING username (default: OpenSSH configuration)")
	flag.BoolVar(&s.Forward, "forward-agent", runtime.GOOS != "windows", "forward the dedicated RING agent (Linux/macOS/WSL); disable with --forward-agent=false")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q; see --help", flag.Arg(0))
	}
	if *showVersion {
		fmt.Println(version)
		return nil
	}
	if homeErr != nil {
		return homeErr
	}
	defer s.Close()
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := browser.New(ctx, &s, filepath.Join(cache, "ringo", "nodes.json"), filepath.Join(config, "ringo", "theme.json"))
	_, err = tea.NewProgram(m).Run()
	return err
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ringo:", err)
		os.Exit(1)
	}
}
