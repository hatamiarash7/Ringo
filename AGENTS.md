# Working on Ringo

Browsing the public RING directory must work without SSH tools, a key, or a participant account. Check SSH prerequisites only when the user chooses **Connect**.

Use [GLOSSARY.md](GLOSSARY.md) when naming node states, filters, and connection options. Keep [README.md](README.md) in sync with changes to CLI flags, key bindings, or platform behavior.

## Where to change behavior

- `internal/inventory`: keep unknown node fields for the details view. Live and cached snapshots share validation and hostname sorting; live responses must also match the API's `resultcount`.
- For organization comparisons, a numeric RING `participant` is a participant ID. Compare ASNs independently when the directory supplies no organization name.
- `internal/browser`: preserve selection by node ID across refreshes and filter changes. A fetch failure keeps the last snapshot and its timestamp; a cache-write failure still shows the new live snapshot.
- `main.go` supplies separate paths for inventory (OS user cache) and theme (OS user config). Write both through `local.Save`, which renames a temporary file in the destination directory.
- `internal/session` builds the SSH command; the browser runs it through `tea.Exec` so SSH gets the terminal and browsing resumes on exit. Pass the full hostname even when forcing IPv4 or IPv6 so OpenSSH host rules apply.
- On Linux, macOS, and WSL, reuse Ringo's private agent even with forwarding off. Pass dynamic values to the embedded `internal/session/connect.sh` as positional arguments. Native Windows bypasses the helper, sets `IdentityAgent=none`, and rejects forwarding.

## Build and verify

- Use the Go version in `go.mod`. `make build` writes the binary to `bin/` and embeds the nearest reachable Git tag (`dev` if none). Make recipes need a POSIX shell; in native PowerShell use `go build -o ringo.exe .` and `go test ./...`.
- `make check` checks gofmt, runs `go vet`, and runs tests. For the offline refresh path alone: `go test -run '^TestOfflineBrowseAndRecovery$' ./internal/browser`.
- Keep tests independent of RING access: serve inventory fixtures with `httptest.NewServer` and send synthetic refresh results and key events to the browser model. On non-Windows, `TestSessionHandoff` stubs `ssh` and `ssh-add` but needs a real `ssh-agent`; it skips if the agent is missing.
- `make dist` cross-builds locally. Published GitHub releases use `.goreleaser.yaml` to upload binaries to the existing release; keep both build definitions in sync when changing targets or version flags.
