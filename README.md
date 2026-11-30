# Ringo

Browse the [NLNOG RING](https://ring.nlnog.net/) from your terminal and connect to a selected node over SSH. The directory is public: you only need a participant account and registered key when you choose **Connect**.

## Get started

From this checkout, with Go 1.27 or newer:

```sh
make build
./bin/ringo
```

On Windows, build and run directly in PowerShell:

```powershell
go build -o ringo.exe .
.\ringo.exe
```

For SSH, install the system OpenSSH client. Linux, macOS, and WSL also need `sh`, `ssh-agent`, and `ssh-add` on `PATH`. The shell helper is bundled inside the binary.

## Find a node

Press `/`, type `AS2848 moscow`, then press Enter to return to the results. Search terms are case-insensitive and can match different fields: hostname, country code or English name, city, datacenter, ASN, and IP addresses. Press `f` to combine country, active/inactive, and independent IPv4 and IPv6 filters. **Has address** and **Reported online** answer different questions: the RING health report is not a live SSH probe.

| Key | Action |
| --- | --- |
| ↑ / ↓, `j` / `k`, PgUp / PgDn | Move through results, or scroll in full-screen details |
| Enter / Esc | Open full details / return; wide terminals also show a preview |
| `/` | Edit search; Enter or Esc keeps the query |
| `f` | Edit filters: ↑↓ selects the field, ←→ changes its value, Enter returns |
| `x` | Reset search and filters (in the filter panel, reset only filters) |
| `a` | Cycle SSH address family: Auto → IPv4 → IPv6, independently of filters |
| `c` | Connect to the selected node; exit SSH to resume browsing |
| `r` | Refresh the directory or retry after a failure |
| `t` | Apply and remember the next theme |
| `q` / Ctrl+C | Quit (Ctrl+C also works while editing search) |

Ringo fetches the [nodes inventory](https://api.ring.nlnog.net/1.0/nodes), sorts by hostname, and keeps your selected node when it is still in the results. The last successful response is saved in `ringo/nodes.json` under your OS user cache directory. On startup a cached snapshot appears while Ringo refreshes it. A failed refresh keeps the snapshot visible with its timestamp and an **Offline data · may be outdated** warning. If there is no snapshot, press `r` to retry.

Themes: Terminal (your terminal palette), Midnight, Nord, Solarized Light, and High Contrast. The selection is stored in `ringo/theme.json` under your OS user configuration directory.

## Connect

The default key is **the file** `~/.ssh/nlnog`. Ringo uses the full node hostname so OpenSSH can apply your `Host *.ring.nlnog.net` settings, including `User` and known-host checks. To override the key or use your assigned RING username explicitly:

```sh
./bin/ringo --user alice --key "$HOME/.ssh/ring key"
```

On Unix, Ringo starts an isolated agent on the first connection, loads the selected key using the normal OpenSSH prompt, and reuses that agent until Ringo exits. Ordinary connections explicitly disable agent forwarding. Native Windows uses `ssh.exe` with the selected key directly and does not need Bash or an agent.

The [RING User Guide](https://ring.nlnog.net/user-guide/#using-the-ring) advises against forwarding your agent to a node. If you specifically need onward authentication, `--forward-agent` opts in for the entire run on Linux, macOS, or WSL. The header indicates forwarding is on. Only the isolated RING agent is forwarded; Ringo does not clear or forward your existing agent. Native Windows rejects this option at connection time.

## Development

`make` lists the targets. `make check` checks formatting, runs `go vet`, and runs tests without contacting RING nodes. `make dist` produces six standalone binaries in `dist/`: Linux, macOS (`darwin`), and Windows, each for AMD64 and ARM64. Builds use `CGO_ENABLED=0`, trim local paths, and omit checkout-specific VCS metadata. Use the same Go toolchain version for reproducible output. Make recipes use a POSIX shell.

Built with Bubble Tea, Bubbles, and Lip Gloss v2. Licensed under [GPLv3](LICENSE).
