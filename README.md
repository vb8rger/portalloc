# portalloc

A small Go CLI for handing out free local ports from a range. It keeps a JSON file of leases so two shell sessions do not pick the same port by accident. This is a learning-sized project: one allocator, one state file, and table tests.

## Quick start

```sh
go install github.com/vb8rger/portalloc@latest
portalloc --range 9000-9100 --lease 60s
```

Example output:

```text
port=9000 expires=2025-01-02T03:05:05Z
```

The lease is written to `.portalloc.json` in the current directory. Run the same command again and it picks the next free port.

## Flags

| Flag | Default | What it does |
| --- | --- | --- |
| `--range` | `9000-9100` | Inclusive range to scan. Start and end must be between 1 and 65535. |
| `--lease` | `60s` | How long a reservation stays valid. Expired entries are dropped on the next read. |
| `--state` | `.portalloc.json` | Path to the JSON state file. Parent directories are created when needed. |
| `--release` | `0` | Release one port, for example `--release 9001`. |
| `--list` | `false` | Print current reservations and exit. |

Ports are checked with a short `net.Listen` probe on `127.0.0.1`. A port that is already busy is skipped. The probe is not a lock: another process can still grab the port between the check and your own bind.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Command completed. |
| `1` | No free port, state file error, or release failed. |
| `2` | Bad flags or invalid range. |

## Common commands

```sh
# list active leases
portalloc --list

# release a port you no longer need
portalloc --release 9001

# use a project-local state file
portalloc --range 7000-7010 --state .tmp/ports.json --lease 30s
```

## Tests

```sh
go test ./...
```

The tests use table cases for range parsing, busy ports, persisted reservations, and expired leases. They do not open real sockets.
