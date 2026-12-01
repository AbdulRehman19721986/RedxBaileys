# REDX Universal Engine — Architecture and Compatibility Contract

Status: architecture baseline; implementation is intentionally isolated on `feat/universal-node-go-core`.
Backup checkpoint: `backup/full-2026-12-02`.
Primary source baseline: `428229d364ca79792f5cfe85efe939097595c74f`.

## Product goal

One REDX WhatsApp protocol engine with two first-class developer interfaces:

- Node.js: keep the existing Baileys-compatible API and event model so existing Node bots can switch the REDX package without editing bot source.
- Go: provide a native Go SDK over the same engine, with idiomatic Go methods, typed events, context cancellation, and stable session storage.

The bot must not be turned into a hybrid application. Runtime complexity belongs inside the REDX library and its adapters.

## Proposed architecture

1. **Shared Go protocol engine** — evaluate whatsmeow as the protocol foundation because it already implements the WhatsApp multi-device client in Go. Keep the engine as a separately licensed Go module/package boundary.
2. **Go SDK** — a native Go facade over the shared engine. Keep the public API stable and versioned.
3. **Node.js compatibility adapter** — a Node package facade that preserves `makeWASocket`, `sock.ev`, existing Baileys event names, message structures, auth options, and the public methods that REDX users already call.
4. **Local transport** — initially evaluate a supervised sidecar using framed IPC (control metadata plus binary frames for media). Avoid JSON/base64 for large media payloads. Use Unix sockets where available and named pipes on Windows; keep a portable fallback.
5. **One connection owner** — one engine owns each WhatsApp session. Node and Go adapters must not create duplicate independent connections for the same account.

This is a design direction, not a claim that full Baileys API parity already exists. Every exposed API needs an explicit compatibility test.

## Licensing boundary — mandatory

The REDX Baileys repository is MIT. The upstream `tulir/whatsmeow` repository declares MPL-2.0. Do not copy whatsmeow source files into MIT-licensed REDX files or remove/alter its notices.

Preferred approach: keep the Go engine in a clearly separated MPL-2.0 module/directory with its original license and notices, and keep REDX adapters/independent code under their applicable licenses. Before release, review the combined distribution and source-offer obligations under MPL-2.0.

## Non-negotiable preservation list

- Preserve the current `Browsers.androidPhone('Chrome')` behavior and Android 15 companion identity used for View Once fanout.
- Preserve the `view_once_unavailable_fanout` handling: emit the unavailable stub and ACK the stanza; do not fabricate a downloadable media payload.
- Preserve the existing View Once regression test at `src/__tests__/Utils/message-view-once.test.ts`.
- Preserve existing Chrome Ubuntu → Android reconnect/handoff behavior relied on by the bot's `.vv` workflow. The actual `.vv` command/bridge is in the bot-side plugin, not a command implemented by this library; this library must preserve the browser/session protocol behavior it relies on. Do not modify the bot repository as part of this library project.
- Preserve pairing behavior, including the current default pairing code and uppercase normalization.
- Preserve existing media CDN fallback, retry, decryption, status, newsletter, LID/PN mapping, and queue optimizations.
- No destructive replacement of the current TypeScript implementation. Keep it available as a compatibility/reference backend until the new engine passes parity and live-account tests.

## Compatibility rules

- Existing Node bots: package swap should be sufficient for supported Baileys APIs. Any unsupported API must fail clearly and be documented; do not silently change message/event semantics.
- Go bots: expose a native Go interface. If targeting existing whatsmeow-based applications, provide a whatsmeow-compatible facade where technically and legally feasible; document unavoidable differences before claiming drop-in compatibility.
- Keep the existing auth/session model readable during the transition. Do not assume whatsmeow and Baileys Signal stores are byte-compatible. Test whether identity/session migration is possible; if not, disclose whether a one-time re-pair is required before release.
- Keep media binary end-to-end; avoid base64 copies and unbounded buffering.
- Preserve event ordering and ACK semantics.
- No bot source edits, no bot-side Go/Node hybridization, and no direct WhatsApp protocol duplication across adapters.

## Benchmark and acceptance gates

Capture baseline numbers from the current REDX implementation before optimization. Benchmark the new engine on the same host, account state, workload, and Node/Go adapter paths.

Measure:
- Idle RSS and heap; connected steady-state RSS.
- CPU at idle and under incoming/outgoing message load.
- Pairing and reconnect time.
- Message/event latency (p50, p95, p99).
- Throughput under controlled sequential and concurrent workloads.
- Media upload/download throughput and peak memory.
- Session save/restore duration and correctness.
- Leak checks over a long-running soak test.

Do not claim a fixed RAM target or superiority over whatsmeow until repeatable measurements prove it.

## Implementation phases

1. **Inventory and baseline** — map every public export, socket method, event, message shape, auth path, patch, and regression test in REDX; record current performance.
2. **Engine spike** — build a minimal isolated Go engine proof-of-concept and framed IPC transport; no production API replacement.
3. **Go SDK** — expose connect, pairing, send/receive, event, media, auth persistence, and lifecycle APIs.
4. **Node compatibility layer** — map Baileys-compatible calls/events/messages and prove existing bot fixtures run without source changes.
5. **Protocol parity** — port REDX-specific behavior only after protocol-by-protocol comparison and tests.
6. **Shadow testing** — compare behavior in test accounts; never connect the same WhatsApp session through two active engines simultaneously.
7. **Release gate** — full tests, benchmarks, licensing review, migration notes, rollback path, and only then consider changing the default engine.

## Explicit non-goals

- Do not rewrite the REDX Mini Bot.
- Do not require bot owners to write a Go manager or Node/Go hybrid.
- Do not remove the current Baileys backend before parity.
- Do not promise impossible recovery of View Once media withheld by WhatsApp.
- Do not bypass WhatsApp account protections or build spam/evasion functionality.

## Performance and memory contract

The new engine is not accepted merely because it is written in Go. It must demonstrate lower steady-state memory and lower event latency than the current REDX TypeScript backend on the same host and workload.

Current prototype optimization:
- Protocol callbacks enqueue already-normalized events into a bounded 64-event FIFO. IPC/stdout delivery runs on a dedicated worker, keeping slow consumer writes off the whatsmeow callback goroutine.
- The queue applies backpressure when full; it does not discard incoming message events. Shutdown drains queued events before the worker exits.
- The queue is deliberately small to constrain retained event payloads. This is a count bound, not yet a byte-weighted bound; large payload transport must move to binary frames before media APIs are enabled.
- Each SQLite session store now uses a bounded one-connection `database/sql` pool rather than the default unbounded pool. This is appropriate for one SQLite file per session and reduces per-session idle connection overhead; concurrency/latency must still be benchmarked before changing the limit.

Required next optimizations:
1. Replace count-only event buffering with byte-weighted backpressure and configurable limits.
2. Use binary IPC frames for media and large protobuf payloads; never base64 media through JSON.
3. Avoid repeated protobuf/JSON marshal-unmarshal cycles by mapping only fields required by the compatibility adapter.
4. Profile whatsmeow history sync, SQL queries, Signal sessions, message retry stores, and caches; disable only features that REDX can prove are unnecessary without breaking LID mappings or session correctness.
5. Reuse bounded buffers only where ownership is explicit; never pool buffers that escape to callers or concurrent handlers.
6. Add heap profiles, allocation benchmarks, GC pause/CPU metrics, and long-running soak tests.
7. Benchmark idle, connected, message burst, reconnect, and media workloads on identical machines against the existing TypeScript backend.

No fixed RAM figure, speed multiplier, or “faster than whatsmeow” claim is valid until those measurements are checked into the repository.

