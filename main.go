package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	tea "charm.land/bubbletea/v2"
	"github.com/hatamiarash7/Ringo/internal/asn"
	"github.com/hatamiarash7/Ringo/internal/browser"
	"github.com/hatamiarash7/Ringo/internal/session"
	"github.com/urfave/cli/v3"
)

var version = "dev"

func run() error {
	home, homeErr := os.UserHomeDir()
	cmd := &cli.Command{
		Name:            "ringo",
		Usage:           "Browse NLNOG RING nodes and connect over SSH",
		HideHelpCommand: true,
		StopOnNthArg:    new(1),
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "maxmind-db", Value: "/opt/maxmind/GeoLite2-ASN.mmdb", Usage: "local GeoLite2-ASN database for node organization details"},
			&cli.BoolFlag{Name: "version", Aliases: []string{"v"}, Usage: "print the build version and exit"},
			&cli.StringFlag{Name: "key", Aliases: []string{"k"}, Value: filepath.Join(home, ".ssh", "nlnog"), Usage: "private key file for RING connections"},
			&cli.StringFlag{Name: "user", Aliases: []string{"u"}, Usage: "assigned RING username (default: OpenSSH configuration)"},
			&cli.BoolFlag{Name: "forward-agent", Aliases: []string{"f"}, Value: runtime.GOOS != "windows", Usage: "forward the dedicated RING agent (Linux/macOS/WSL); disable with --forward-agent=false"},
		},
		OnUsageError: func(_ context.Context, _ *cli.Command, err error, _ bool) error {
			return cli.Exit(fmt.Sprintf("ringo: %s; see --help", err), 2)
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.NArg() != 0 {
				return fmt.Errorf("unexpected argument %q; see --help", cmd.Args().First())
			}
			if cmd.Bool("version") {
				fmt.Println(version)
				return nil
			}
			if homeErr != nil {
				return homeErr
			}
			return browse(ctx, &session.Session{
				Key: cmd.String("key"), User: cmd.String("user"), Forward: cmd.Bool("forward-agent"),
			}, cmd.String("maxmind-db"))
		},
	}
	return cmd.Run(context.Background(), os.Args)
}

func browse(ctx context.Context, s *session.Session, dbPath string) error {
	defer s.Close()
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	db := asn.Open(dbPath)
	defer db.Close()
	m := browser.New(ctx, s, filepath.Join(cache, "ringo", "nodes.json"), filepath.Join(config, "ringo", "theme.json"), db)
	_, err = tea.NewProgram(m).Run()
	return err
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ringo:", err)
		os.Exit(1)
	}
}
