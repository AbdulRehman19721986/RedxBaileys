# REDX Go-First Backend Migration Plan

## Product goal

REDX Baileys is to become a Go-first WhatsApp engine with two public SDKs:
- Native Go SDK for Go bot developers.
- Node.js/Baileys compatibility SDK for existing REDX bots.

Both SDKs must call the same Go engine. After parity is proven, the Node adapter should not keep a second, parallel WhatsApp protocol implementation alive. Existing bot source should not need business-logic rewrites merely because the engine is Go-backed.

The goal is lower resident memory, lower message latency, faster session startup/reconnect and higher concurrent-session throughput. Go is a means to reach those goals, not proof by itself. Every migration stage requires same-host measurements against the current TypeScript implementation.

## Workloads to move into Go

### 1. Session and connection lifecycle — highest priority
- Session open/close, login state, connect, disconnect and reconnect state machine.
- Backoff with jitter, network-change handling, keepalive and stale connection cleanup.
- Pairing QR/code generation, custom REDX pairing-code algorithm and pairing result handling.
- Session persistence, key updates, device/LID/PN mappings and safe schema migrations.
- Single-flight reconnect protection so simultaneous triggers do not create multiple sockets.

### 2. Inbound message pipeline — highest priority
- WebSocket frame read, Noise decode, binary-node/protobuf decode.
- Message normalization, decryption, sender/device resolution and deduplication.
- ACK/stanza handling, receipts, retries, message ordering and event emission.
- History-sync and app-state processing with bounded concurrency.
- Backpressure and per-session ordering without blocking the network reader.
- View Once fanout/ACK/stub behavior and REDX .vv compatibility.

### 3. Outbound message pipeline — highest priority
- Message construction/validation, protobuf encoding and encryption.
- Per-session send queue, rate limits, retry policy and send-result mapping.
- Text, media, buttons, lists, polls, reactions, edits, deletes, forwarding, group and newsletter sends.
- Binary media transport and upload/download encryption, hashes, CDN selection and retry.
- Preserve all current Baileys method signatures and event semantics in the Node adapter.

### 4. WhatsApp query/API surface
Move protocol-backed APIs into Go, not into separate HTTP requests:
- User/contact and USync queries.
- Group/community metadata, participants and group mutations.
- Chat archive/mute/pin/delete, presence, privacy and profile operations.
- Business/catalogue, newsletter/channel, labels and supported call events.
- Message receipts, history sync, app-state sync and LID/PN resolution.

The Node SDK should proxy these methods over the local engine control channel; the Go SDK should call the same engine methods directly. The control protocol must be versioned and typed. It must not require developers to run a remote HTTP server just to call a WhatsApp protocol API.

### 5. Shared runtime services
- Bounded per-session worker pools and queues.
- Byte-weighted backpressure, not only event-count limits.
- Efficient caches with explicit TTL, maximum bytes/items and eviction metrics.
- Low-allocation event mapping; avoid repeated protobuf -> JSON -> JS conversions where possible.
- Binary IPC frames for media and large payloads. JSON-lines is control-plane only.
- Structured logs, metrics, health/status and crash-safe shutdown.

## Target architecture

Existing Node bot -> Baileys-compatible Node SDK -> versioned local IPC (control + binary data frames) -> REDX Go engine.

The Go engine owns session/reconnect management, WhatsApp protocol + Noise + protobuf, inbound/outbound pipelines, WhatsApp query/API modules, bounded queues/caches/storage and media crypto/CDN pipeline. The Native Go SDK calls the same engine. Optional Rust bridge remains for profiled crypto/media hot paths.

The existing Rust bridge is retained until profiling proves a specific operation should move or be removed. Avoid having Node, Go and Rust all independently own the same session or protocol state.

## Compatibility rules
1. Existing makeWASocket remains on the current TypeScript engine until each parity gate passes.
2. No silent fallback that changes behavior or drops events.
3. Node adapter preserves event names, payload shapes, ordering guarantees, errors and public method signatures.
4. Existing REDX custom pairing, Android companion profile, .vv, View Once behavior and session lifecycle are release blockers.
5. Baileys auth files and whatsmeow SQL sessions are different formats. Never point one engine at the other's session directory. Provide a verified migration or clearly documented one-time re-pair.
6. No production bot should be asked to test an incomplete adapter. Use automated protocol fixtures and a dedicated test account first.

## Performance acceptance gates
Benchmark old and new engines on the same host, Go/Node versions, account type, network and workload. Record:
- Idle RSS and heap after warm-up.
- Connected RSS per session and incremental memory per additional session.
- CPU at idle, steady traffic and message bursts.
- P50/P95/P99 inbound-to-event and send-to-ACK latency.
- Connect and reconnect duration, including repeated network failures.
- Throughput and queue wait under burst load.
- Allocations/op, GC CPU/pause, goroutine count, open file descriptors and SQLite query latency.
- Memory after a long soak and after repeated connect/disconnect cycles.

Workloads: idle 1/10/50 sessions; steady inbound and outbound messages; 100/1,000 message bursts; history sync; reconnect storms; text and media send/receive. Include a stable baseline, test environment, scripts and raw results in the repository. Do not publish fixed RAM or speed multipliers until results reproduce.

## Implementation sequence
1. Finish the Go session engine, custom pairing and reconnect state machine.
2. Port inbound decode/decrypt/ACK/event path and prove event parity.
3. Port outbound message construction/send/retry and prove send parity.
4. Port WhatsApp query APIs by module, with fixtures and API parity tests.
5. Add binary IPC and media pipeline; remove base64 transport for binary content.
6. Add Go SDK and complete Node compatibility facade.
7. Run multi-session soak/performance suite, security review and session migration tests.
8. Only then enable Go engine as the default and prepare a release.

## Current prototype limitations
The current Go sidecar is only a control-plane prototype with open/connect/pairPhone/sendText/status/disconnect/close. It is not yet a replacement for makeWASocket. Custom pairing is not ported; View Once support is partial; media transport, broad message methods, WhatsApp query APIs and complete event parity are missing. This document describes the target, not completed functionality.


## Native Go SDK preview

A first native Go facade is now available under `universal/sdk`. It wraps the same Go session engine used by the local sidecar:

```go
client, err := redx.NewClient(ctx, redx.Options{
    DatabasePath: "./sessions/primary.db",
}, func(event redx.Event) {
    log.Printf("%s: %s", event.Name, event.Data)
})
if err != nil {
    log.Fatal(err)
}
defer client.Close()

if err := client.Connect(); err != nil {
    log.Fatal(err)
}
```

Runnable sample: `universal/examples/native-go`.

The local Node-to-Go sidecar protocol is JSON Lines for control messages only and is now explicitly versioned (`protocolVersion: 1`). The compiled CLI is exercised by an integration test and a CI executable smoke test. CI also runs Go's race detector, coverage, vet, the event queue benchmark, and the Node TypeScript package build.

This SDK is an early foundation, not the final Baileys facade: it currently exposes session lifecycle, phone pairing, status and text send. Rich messages, media, complete Baileys event/API parity, custom REDX pairing integration and .vv behavior remain release blockers.


## Native Go message methods (December 2026 batch)

The native Go SDK and JSONL sidecar now expose:

- `SendMedia`: image, video, document and audio. Byte payloads use `whatsmeow.Client.Upload`; file paths use `UploadReader` so large files do not need to be read fully into memory before upload.
- `SendButton`: Baileys-shaped title/body/footer and 1–3 legacy response buttons, encoded as WhatsApp `ButtonsMessage`.
- `SendPoll`: text poll with 2–12 unique options and selectable-option count.
- `SendLocation`: static `LocationMessage` or live `LiveLocationMessage`.
- `SendContact`: one vCard or a contacts array.
- `KeepAlive`: enables whatsmeow WebSocket ping/pong and its native reconnect recovery.

The Go client also runs a reconnect supervisor that retries a logged-in session after a disconnection with a 3-second delay. Intentional `Disconnect` and `Close` disable that supervisor. Session credentials continue to live in the SQLite whatsmeow store; restarting the process reopens the same database and reuses credentials. This does not migrate Baileys auth folders: a Baileys session still needs a supported migration or a one-time re-pair.

Keepalive reduces idle disconnects; it cannot guarantee a connection through device sleep, network loss, WhatsApp server maintenance, account logout, or revoked linked-device sessions. Automatic recovery is not a promise of zero disconnects.

The CLI JSONL methods are `keepAlive`, `sendMedia`, `sendButton`, `sendPoll`, `sendLocation`, and `sendContact`. For `sendMedia`, provide `params.media` with `kind`, optional `mimeType`, `fileName`, `caption`, or `path`; alternatively pass base64 data in `params.data`. The native SDK request structs are exported from package `sdk`.

The CLI integration test injects a deterministic fake session to verify the complete JSONL request/response lifecycle without sending real WhatsApp messages. A live send test still requires a paired WhatsApp account, a real recipient JID, and media fixtures.


## December 2 Go API expansion

The current experimental transport now includes group metadata/list/create/leave/participant changes/name/topic, presence updates/subscription/chat composing, read/played receipts, and encrypted incoming attachment download. These are available through the local JSONL sidecar, Node GoEngineClient, opt-in Go socket facade, and native Go SDK. Downloaded bytes are transferred through a local temporary file rather than JSON/base64 expansion.

This does not close the parity gates. Group invite/approval/settings and community APIs, remaining message operations, exact Baileys event normalization, history/app-state completeness, custom REDX pairing handshake, exact View Once ACK/stub/.vv handoff, and binary streaming IPC remain open. The pairing-code derivation helper is not a substitute for wiring the custom code into the actual WhatsApp linking handshake.

Authentication policy for this stage: keep Baileys auth files untouched; use a distinct whatsmeow SQLite database and explicitly re-pair once on a dedicated test account. There is no automatic cross-format auth migration claim. Do not point the SQLite store at the existing Baileys auth directory.
