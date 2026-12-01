# REDX Universal Engine — Go Core (Phase 1)

This directory is the first isolated Go-engine proof of concept. It does not replace the current TypeScript Baileys implementation.

## Current scope

- Native Go client package backed by a pinned whatsmeow revision.
- SQLite-backed multi-device session storage.
- QR and phone-code pairing events.
- Text-message sending.
- Connection status and lifecycle events.
- JSON Lines process protocol for a future Node.js compatibility adapter.
- Incoming message event mapping, including View Once wrapper metadata.

## Build

Requires Go 1.27.4 and CGO enabled for the SQLite driver.

```sh
cd universal
go mod tidy
go test ./...
go build -o ../bin/redx-engine ./cmd/redx-engine
```

On Windows, build with an executable suffix:

```powershell
go build -o ..\bin\redx-engine.exe .\cmd\redx-engine
```

## JSON Lines protocol

The process reads one JSON request per stdin line and writes one response or event per stdout line.

```json
{"id":"1","session":"primary","method":"open","params":{"databasePath":"./sessions/primary.db"}}
{"id":"2","session":"primary","method":"connect","params":{}}
{"id":"3","session":"primary","method":"pairPhone","params":{"phone":"923001234567"}}
{"id":"4","session":"primary","method":"sendText","params":{"jid":"923001234567@s.whatsapp.net","text":"Hello from REDX"}}
{"id":"5","session":"primary","method":"status","params":{}}
```

Events use `type=event`, `session`, `event`, and `data`. RPC replies use `type=response`, `id`, and either `result` or `error`.

## Compatibility status

This is not yet a Baileys drop-in adapter. The existing `makeWASocket` API remains the default and is intentionally untouched. Before switching it, REDX must implement and test auth migration, full socket method coverage, event ordering, message/protobuf shape conversion, media upload/download, groups, newsletters, app-state sync, retries, and reconnect semantics.

The Whatsmeow device store is not byte-compatible with Baileys/libsignal auth files. A one-time re-pair or a separately validated migration may be required. Do not point this engine at the existing Baileys auth directory.

## View Once and .vv preservation

Whatsmeow's event model exposes `IsViewOnce`, `IsViewOnceV2`, and `IsViewOnceV2Extension`. The adapter maps the first two flags into the event envelope for parity work. REDX's Android 15 browser identity, unavailable-fanout ACK/stub behavior, and bot-side .vv handoff remain explicit acceptance tests; this initial Go proof of concept does not claim parity for those behaviors.
