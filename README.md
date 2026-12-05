# borgeous

[![CI](https://github.com/mike503/borgeous/actions/workflows/ci.yml/badge.svg)](https://github.com/mike503/borgeous/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Opinionated Borg backup wrapper. One static Go binary, one `config.yml`, Borg 1.4.x does the heavy lifting.

Built as a smaller alternative to [borgmatic](https://torsion.org/borgmatic/): fewer knobs, stable config shape, same binary on the host and in a container (Unraid-friendly).

> **Status:** early scaffold. `validate` and config parsing work; `run` / dumps / daemon / verify are stubs. See [ROADMAP.md](ROADMAP.md).

## Why

borgmatic is powerful but heavy: huge option surface, config format churn, and install paths that differ across pip / distro packages / containers. borgeous targets a handful of Linux hosts (own gear + a few favor customers) with:

- One Go static binary + Borg standalone (no host Python)
- Simple YAML; unknown keys are rejected
- Host cron **or** container daemon (`schedule`)
- Database dumps (MariaDB / MySQL / Postgres), including Docker-hosted DBs
- Multi-repo with per-repo retention / append-only
- Read-back verify (canary + dump trailers), not a full restore UI

## Requirements

- Linux (amd64; arm64 planned)
- [Borg](https://www.borgbackup.org/) **1.4.x** on `$PATH` (host) or bundled in the image
- SSH access to remotes (key file optional per repo)

## Install

### Release binary (linux/amd64)

Tagged releases (`v*`) publish a static binary and SHA-256 checksum:

```bash
ver=0.1.0   # without the leading v
curl -fsSL -o borgeous \
  "https://github.com/mike503/borgeous/releases/download/v${ver}/borgeous-${ver}-linux-amd64"
curl -fsSL -o borgeous.sha256 \
  "https://github.com/mike503/borgeous/releases/download/v${ver}/borgeous-${ver}-linux-amd64.sha256"
sha256sum -c borgeous.sha256
chmod +x borgeous
sudo install -m 755 borgeous /usr/local/bin/borgeous
```

CI builds on `master` also upload the same artifact shape as a workflow artifact (not a GitHub Release).

### From source

```bash
git clone https://github.com/mike503/borgeous.git
cd borgeous
make test build          # → bin/borgeous
./bin/borgeous version
```

## Quick start

```bash
mkdir -p ~/.config/borgeous
cp config.example.yml ~/.config/borgeous/config.yml
# set passphrase_file / repositories / sources
# passphrase file = raw secret; trailing newline is trimmed
./bin/borgeous validate -v
# later: borgeous init && borgeous run
```

Config lookup order: `--config` → `$BORGEOUS_CONFIG` → `$HOME/.config/borgeous/config.yml` (if `HOME` is unset under cron, resolved from the current user).

## Commands

| Command | Purpose |
|---------|---------|
| `run` | dumps → create → prune → compact → due checks → verify → healthcheck |
| `init` | `borg init` (`repokey-blake2`) on missing repos; prompt to export keys |
| `check` | `borg check` now |
| `verify` | read-back sanity check |
| `daemon` | run on `schedule`; never overlap |
| `validate` | parse config, reject unknown keys (live access checks TBD) |
| `borg <repo> -- …` | pass-through with that repo’s environment |
| `version` | print build version |

Global flags: `--config`, `--dry-run`, `--repo <label>`, `-v`.

## Config sketch

```yaml
name: web1
passphrase_file: ./passphrase
sources: [/etc, /root, /home, /var/www]
repositories:
  - label: vault
    path: ssh://borg0@example.net:9222/./repo
databases:
  - name: main
    type: mariadb
healthcheck: 'curl -sS -o /dev/null "https://example.com/report/:id/:status"'
```

See [config.example.yml](config.example.yml) and [ROADMAP.md](ROADMAP.md). Compose layout: [compose.example.yml](compose.example.yml).

## Design notes (v1)

- **Not** a restore product, web UI, or Borg reimplementation
- Failing one DB/repo does not stop the others; **do not prune** a series if that run’s create failed
- Borg exit `1` = warning; `2+` = failure
- Archives: `<name>-files-{now}` and `<name>-db-<instance>-{now}`
- Container: host `/` at `/host` (`BORGEOUS_HOST_ROOT`), config at `/config`, state at `/state`
- Logging to stderr only; lock at `state_dir/borgeous.lock`
- No generic shell hooks — healthcheck command + database dumps are first-class
- Healthcheck tokens: `:id` (run id), `:status` (`started` | `completed` | `failed`)

## Releases

| Trigger | Tests | Output |
|---------|-------|--------|
| Push / PR to `master` | required | Workflow artifact `borgeous-linux-amd64` |
| Tag `v*` (semver, e.g. `v0.1.0`) | required | [GitHub Release](https://github.com/mike503/borgeous/releases) + same binary/checksum |

```bash
git tag -a v0.1.0 -m "v0.1.0"
git push origin v0.1.0
```

## Migrating from borgmatic

Existing archives named `{hostname}-{timestamp}` are **not** matched by borgeous prune patterns. Retire them by hand. Test against a **new** repo before pointing at an existing one.

## Development

```bash
make test vet smoke   # unit tests + example-config validate
make dist GOOS=linux GOARCH=amd64
```

## License

[MIT](LICENSE)
