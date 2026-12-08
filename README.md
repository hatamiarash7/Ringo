# Ringo

Browse the [NLNOG RING](https://ring.nlnog.net/) from your terminal and connect to a selected node over SSH. The directory is public: you only need a participant account and registered key when you choose **Connect**.

![screenshot](./.github/sc.jpg)

## Get started

From this checkout, with Go 1.27 or newer:

```sh
make build
./bin/ringo
```

To put `ringo` on your `PATH`, run `make install` (with `sudo` unless `/usr/local/bin` is writable). It builds the binary and copies it to `/usr/local/bin`; set `PREFIX=` to install elsewhere, and run `make uninstall` to remove it.

On Windows, build and run directly in PowerShell:

```powershell
go build -o ringo.exe .
.\ringo.exe
```

For SSH, install the system OpenSSH client. Linux, macOS, and WSL also need `sh`, `ssh-agent`, and `ssh-add` on `PATH`. The shell helper is bundled inside the binary.

Run `ringo -v` (or `ringo -version`) to print the build version. Use `ringo -h` to list all flags and their aliases. `make build` and `make dist` embed the nearest Git tag reachable from the commit being built. Builds with no reachable tag and plain `go build` binaries print `dev`.

## Find a node

Press `/`, type `AS2848 moscow`, then press Enter to return to the results. Search terms are case-insensitive and can match different fields: hostname, country code or English name, city, datacenter, ASN, and IP addresses. Press `f` to combine country, active/inactive, and independent IPv4 and IPv6 filters. **Has address** and **Reported online** answer different questions: the RING health report is not a live SSH probe.

| Key                           | Action                                                                                                                                                                            |
| ----------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ↑ / ↓, `j` / `k`, PgUp / PgDn | Move through results, or scroll in full-screen details                                                                                                                            |
| Enter / Esc                   | Open full details / return; wide terminals also show a preview                                                                                                                    |
| `/`                           | Edit search; Enter or Esc keeps the query                                                                                                                                         |
| `f`                           | Edit filters: ↑↓ selects a field, ←→ changes its value. In Country, type a code or English name prefix (`u`, then `s` for US). Backspace edits; Enter or Esc keeps the selection. |
| `x`                           | Reset search and filters. In Filters, reset only filters unless Country is focused, where letters are search input.                                                               |
| `a`                           | Cycle SSH address family: Auto → IPv4 → IPv6, independently of filters                                                                                                            |
| `c`                           | Connect to the selected node; exit SSH to resume browsing                                                                                                                         |
| `r`                           | Refresh the directory or retry after a failure                                                                                                                                    |
| `t`                           | Apply and remember the next theme                                                                                                                                                 |
| `q` / Ctrl+C                  | Quit. Use Ctrl+C while typing in Search or Country.                                                                                                                               |

Ringo fetches the [nodes inventory](https://api.ring.nlnog.net/1.0/nodes), sorts by hostname, and keeps your selected node when it is still in the results. The last successful response is saved in `ringo/nodes.json` under your OS user cache directory. On startup a cached snapshot appears while Ringo refreshes it. A failed refresh keeps the snapshot visible with its timestamp and an **Offline data · may be outdated** warning. If there is no snapshot, press `r` to retry.

The **ORGANIZATION** section looks up the node’s directory IPv4 in `/opt/maxmind/GeoLite2-ASN.mmdb`. To use another local GeoLite2-ASN file, run `ringo --maxmind-db PATH`. A missing database or an unsuccessful lookup shows an error in the section; live and offline browsing still work.

Ringo shows the registered and MaxMind ASNs side by side. A different ASN can indicate hosted or leased address space; it does not establish who owns the IP. Ringo compares organization names only when both are available, ignoring case, spacing, and punctuation. A numeric RING participant ID is shown as an ID and never compared to a name. MaxMind data stays out of search, filters, and saved snapshots.

Press `t` to cycle through Terminal (your terminal palette), Midnight, Nord, Solarized Light, High Contrast, Dracula, Gruvbox, Everforest, and Daybreak. Solarized Light and Daybreak use light backgrounds. Your selection is stored in `ringo/theme.json` under your OS user configuration directory.

## Connect

The default key is **the file** `~/.ssh/nlnog`. Ringo uses the full node hostname so OpenSSH can apply your `Host *.ring.nlnog.net` settings, including `User` and known-host checks.

```text
Host *.ring.nlnog.net
    User name
    IdentityFile ~/.ssh/nlnog
    UserKnownHostsFile ~/.ssh/known_hosts_ring
```

To override the key or use your assigned RING username explicitly:

```sh
./bin/ringo --user alice --key "$HOME/.ssh/ring_key"
```

The short forms are `-u` for `--user` and `-k` for `--key`.

On Linux, macOS, and WSL, Ringo forwards a dedicated agent by default, so you can authenticate onward from the selected node. It starts the agent on the first connection, loads the selected key using the normal OpenSSH prompt, and reuses it until Ringo exits. The header shows the forwarding state. Your regular agent is never cleared or forwarded.

Use `ringo -f=false` (or `ringo --forward-agent=false`) for direct connections without forwarding, as recommended by the [RING User Guide](https://ring.nlnog.net/user-guide/#using-the-ring). Native Windows defaults to direct `ssh.exe` connections; it does not support isolated forwarding or require Bash.

## Development

`make` lists the targets. `make check` checks formatting, runs `go vet`, and runs tests without contacting RING nodes. `make dist` produces six standalone binaries in `dist/`: Linux, macOS (`darwin`), and Windows, each for AMD64 and ARM64. Builds use `CGO_ENABLED=0`, trim local paths, and omit checkout-specific VCS metadata. Use the same Go toolchain version for reproducible output. Make recipes use a POSIX shell.

Distribution filenames include the version, for example `dist/ringo-linux-amd64-v1.2.3` and `dist/ringo-windows-arm64-v1.2.3.exe`.

Built with Bubble Tea, Bubbles, and Lip Gloss v2. Licensed under [GPLv3](LICENSE).
