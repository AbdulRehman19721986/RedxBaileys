# REDX Universal Engine — Go Core (experimental integration)

The Go core and JSONL sidecar are implemented as an experimental engine. The TypeScript Baileys socket remains the production default; the Go sidecar is not yet a drop-in replacement.

## Current scope

- Native Go client package backed by the REDX whatsmeow fork with caller-defined phone-link codes.
- SQLite-backed multi-device session storage.
- QR pairing and phone-code pairing with a custom eight-character code (defaults to `REDXMINI` in the Node facade).
- Text, media, button, poll, location, and contact sending RPCs.
- Connection status, QR/phone pairing events, and lifecycle events.
- Node.js JSONL client methods for all six sending operations.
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
{"id":"3","session":"primary","method":"pairPhone","params":{"phone":"923001234567","customCode":"REDXMINI"}}
{"id":"4","session":"primary","method":"sendText","params":{"jid":"923001234567@s.whatsapp.net","text":"Hello from REDX"}}
{"id":"5","session":"primary","method":"status","params":{}}
```

Events use `type=event`, `session`, `event`, and `data`. RPC replies use `type=response`, `id`, and either `result` or `error`.

## Compatibility status

The current Node `GoEngineClient` exposes the JSONL sidecar operations directly, including rich-message send RPCs. It is not yet a Baileys `makeWASocket` drop-in adapter. The existing `makeWASocket` API remains the production default and is intentionally untouched.

Before routing existing bots through Go, REDX still needs a Baileys-compatible socket facade, exact event and protobuf conversion, incoming media handling, groups/contacts/receipts/app-state APIs, retry semantics, and end-to-end regression coverage for the existing REDX patches.

The Whatsmeow device store is not byte-compatible with Baileys/libsignal auth files. No automatic Baileys-to-SQLite auth migration is implemented; a one-time re-pair or a separately validated migration may be required. Do not point this engine at the existing Baileys auth directory. Do not set a production bot to Go mode expecting existing Baileys credentials to be reused.

## View Once and .vv preservation

Whatsmeow's event model exposes `IsViewOnce`, `IsViewOnceV2`, and `IsViewOnceV2Extension`. The adapter maps the first two flags into the event envelope for parity work. REDX's Android 15 browser identity, unavailable-fanout ACK/stub behavior, and bot-side .vv handoff remain explicit acceptance tests; this initial Go proof of concept does not claim parity for those behaviors.

## Experimental Node.js facade

The package exports `makeGoEngineSocket` as a separate opt-in API. It opens the Go sidecar and optionally connects. The current facade maps only text `sendMessage` to the Go engine and forwards engine events when emitted. It is not a drop-in Baileys socket. Existing Baileys auth state cannot currently be migrated automatically into whatsmeow SQLite; pair a separate Go session and use a separate database path. The default `makeWASocket` implementation remains the original Node.js Baileys implementation.

### Go socket facade: current supported message surface

The opt-in `makeGoEngineSocket()` facade forwards every event emitted by the Go sidecar (including future event names), and exposes `connect()`, `keepAlive()`, `status()`, `end()`, and `close()`. Its `sendMessage(jid, content)` currently maps text, image/video/audio/document (local file path or in-memory bytes), location, poll, contact cards, and legacy response buttons to the Go RPC methods.

Remote media URLs are not fetched by the Go engine; pass a local `path` or `data`. `logout()` deliberately reports unsupported rather than pretending that closing the process logs the WhatsApp device out. Custom pairing-code parity, Baileys-compatible auth-state migration, full Baileys event payload parity, group management, receipts, presence, media download, and the full `makeWASocket` surface remain incomplete. The default Node/Baileys socket is unchanged and remains the production-compatible path.


### Additional experimental Go APIs

The Go SDK and local sidecar also expose group metadata/list/create/leave/member changes, group subject/description changes, online/offline and composing/paused presence, presence subscriptions, read/played receipts, and encrypted attachment download. The Node Go socket facade provides corresponding Baileys-style method names for this subset. For large outgoing media, pass a local file `path`; in-memory JSONL media is capped at 1 MiB. Downloaded attachments are returned through a short-lived local temp file, then read and removed by the SDK.

These methods are an initial subset, not full Baileys parity. Incoming event payloads are forwarded but not yet normalized to exact Baileys snapshots. Custom REDX pairing-code handshake integration, automatic auth migration, group invite/approval/settings, remaining message operations, communities/business/newsletters/calls, exact View Once ACK/stub/.vv handoff and binary streaming IPC remain incomplete. Existing Baileys auth remains untouched; Go uses its own SQLite session and requires a separate one-time re-pair.
