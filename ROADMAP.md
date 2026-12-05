# ROADMAP

Build order and open decisions for borgeous.

## Phase 0 — scaffold (done)

- [x] Go module `github.com/mike503/borgeous`
- [x] CLI stub (`run`, `init`, `check`, `verify`, `daemon`, `validate`, `borg`, `version`)
- [x] Config load / defaults / path resolution / `${VAR}` expansion / unknown-key reject
- [x] Unit tests for config + dump pattern helpers
- [x] Example config, Compose, Dockerfile stub, Makefile, README
- [x] MIT license; public GitHub repo
- [x] CI on `main` (test + smoke + linux/amd64 artifacts) and `v*` GitHub Releases
- [x] Decisions: stderr logging, fixed lock path, `borg` on PATH, no generic hooks, healthcheck command tokens

## Phase 1 — host `run` without databases

- [ ] Lock file at `state_dir/borgeous.lock` (no concurrent runs)
- [ ] Borg env wiring (`BORG_PASSPHRASE` / file / command, `BORG_RSH`, `BORG_BASE_DIR`); passphrase file = raw secret, trim trailing newline
- [ ] `init` (repokey-blake2) + key-export prompt
- [ ] `create` files archive (`<name>-files-{now}`), excludes, `one_file_system`, compression
- [ ] `prune` + `compact` (skip `append_only` repos; skip prune if create failed)
- [ ] `--dry-run` / `--repo` / `-v`
- [ ] Healthcheck command with `:id` / `:status` (`started` | `completed` | `failed`)
- [ ] Integration test: local Borg repo round-trip

## Phase 2 — verify + scheduled checks

- [ ] Canary file in files archive; `borg extract --stdout` compare
- [ ] Due `borg check` (repository / archives) from `checks.*.every` + state timestamps
- [ ] `verify` and `check` commands
- [ ] Failure aggregation → non-zero exit

## Phase 3 — database dumps

- [ ] MariaDB/MySQL three-pass dump → `state_dir/dumps/<instance>/<db>.sql` (0600)
- [ ] Postgres `pg_dumpall --globals-only` + per-DB `pg_dump`
- [ ] `skip_databases` / `skip_tables` / `skip_table_data` (skip_tables wins)
- [ ] Password via env/file/socket; never on argv or in logs
- [ ] Separate db archives with small chunker params
- [ ] Remove dumps after all repos finish
- [ ] Verify dump completion trailers
- [ ] Integration: dump → restore into empty server

## Phase 4 — container / Unraid

- [ ] Pin Borg 1.4.x in Dockerfile (amd64 + arm64)
- [ ] `host_root` / chroot for client tools; path translation for excludes
- [ ] `docker_container` dumps via host Docker socket through chroot
- [ ] `daemon` with cron schedule + overlap guard
- [ ] Same archive paths in host mode and container mode

## Phase 5 — polish

- [ ] linux/arm64 release binaries
- [ ] Multi-arch container image
- [ ] Contrib notes / expanded `borgeous help`
- [ ] Optional: `exclude_from`, mount warnings in `validate`

## Non-goals (v1)

- Web UI, restore wizard, Windows
- Replacing Borg itself
- Supporting every borgmatic option
- Generic before/after shell hook globs (healthcheck + dumps cover the real cases)

## Open questions

1. **Cron library** — embed a small cron parser vs `robfig/cron`? (Phase 4)
2. **Container Borg pin** — exact 1.4.x release + checksums for amd64/arm64
3. **Phase 1 first host** — which machine/paths? Local-disk Borg repo OK for integration tests?
4. **Healthcheck command failure** — warn-only vs fail the run?
