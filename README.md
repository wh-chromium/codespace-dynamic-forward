# codespace-dynamic-forward

Route many GitHub Codespaces that all expose the **same** local ports (e.g. 443,
8000) through one shared set of local output ports. Only one codespace is
connected at a time; switch between them instantly.

Binary: `codespacedf`. Standard library only (no third-party dependencies).

## How it works

- A **template** lists remote codespace ports and their local output ports.
  The default template maps `8080`. Each codespace maps to one template.
- On start, active codespaces are probed via the `gh` CLI. Every remote port is
  forwarded to a private random **proxy** port (`gh codespace ports forward`).
- The engine binds the shared output ports and routes them to the **selected**
  codespace's proxy ports. When nothing is selected, output ports return `404`.
- Traffic (bytes/packets in and out) is metered per port, both lifetime and over
  a rolling 60-second window.

```
client → output port (8080) → router → proxy port → gh tunnel → codespace
```

## Build

```sh
go build -o codespacedf ./cmd/codespacedf
```

## Commands

| Command            | Action                                              |
| ------------------ | --------------------------------------------------- |
| `start`            | probe and take over output ports (bail if in use)   |
| `force-start`      | like `start`, but kill any process holding a port   |
| `list`             | list available codespaces                           |
| `select <name>`    | connect a codespace to the output ports             |
| `reset`            | disconnect the active codespace                     |
| `status`           | show active codespace and traffic                   |
| `show`             | open the web UI in a browser                        |
| `exit`             | stop the running daemon                             |

`start`/`force-start` run the daemon in the foreground; the other commands talk
to it over its local HTTP API.

## Web UI

Served on the configured `web_port` (default `7070`). Each codespace is a colored
tab — click to select, click the active tab to reset. Below the tabs a
task-manager-style monitor charts per-port traffic over the last 60 seconds,
updating every second.

## Configuration

`codespacedf-config.json` lives next to the executable and is created with
defaults on first run:

```json
{
  "templates": [{ "name": "default", "ports": [{ "codespace_port": 8080 }] }],
  "codespaces": [{ "name": "my-codespace", "template": "default", "active": true }],
  "web_port": 7070
}
```

A port mapping with only `codespace_port` uses that same number locally; add
`local_port` to remap.

## Tests

```sh
go test ./...
```
