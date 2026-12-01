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
