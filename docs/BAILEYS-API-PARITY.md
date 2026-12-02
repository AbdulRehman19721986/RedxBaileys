# REDX Baileys API Parity Inventory

Baseline: `main` at `428229d364ca79792f5cfe85efe939097595c74f`.
Working branch: `feat/universal-node-go-core`.

This document records the real public surface that must be preserved before the Go engine can replace the current implementation. It is deliberately a checklist, not a claim that parity is complete.

## Public entry points

The current package entry point exports:

- `makeWASocket` as named and default export.
- WA protobuf definitions.
- Utilities and authentication helpers.
- Public Types and Defaults.
- WABinary, WAM and WAUSync helpers.
- Optional in-memory store.

The compatibility target is the existing package API and event map, not just the small set of methods in the first Go prototype.

## Socket capability groups

| Area | Existing REDX API / behavior | Go prototype |
|---|---|---|
| Connection | WebSocket lifecycle, Noise handshake, keepalive, reconnect signals, logout/end | Basic connect/disconnect; reconnect parity not established |
| Authentication | Baileys credentials, libsignal key store, prekeys, app-state keys, multi-file auth | whatsmeow SQL device store only |
| Pairing | QR, custom pairing code (default `REDXMINI`), uppercase normalization, registration and companion identity | QR and generated phone-linking code only; REDX custom-code parity is NOT implemented |
| Messages | sendMessage, relayMessage, edit, delete, forward, reactions, polls, receipts, retry and ACK | Text/media/button/poll/location/contact sends; read/played receipts; edits, deletes, forwards and reactions remain incomplete |
| Media | upload/download, encrypted media, retry, CDN fallback, thumbnail and metadata | Encrypted media upload and DownloadAny receive path; binary download uses local temp-file IPC; thumbnails, streaming and complete retry/CDN parity remain incomplete |
| Message events | upsert/update/delete/reaction/media-update and history sync | Basic upsert envelope only |
| View Once | wrapper handling, Android 15 companion profile, unavailable fanout ACK/stub, message metadata | Android-phone companion registration profile is now configured; View Once flags are exposed. Exact fanout ACK/stub parity is NOT implemented |
| Chats | presence, profile, status, blocklist, chat modification, labels, quick replies, privacy and app-state sync | Online/offline, composing/paused, presence subscription and read/played receipts; remaining chat APIs are incomplete |
| Groups | metadata, create/leave, participant updates, invite links, approvals, settings and ephemeral mode | Metadata, joined groups, create/leave, participant add/remove/promote/demote, name and topic; invite/settings/approval parity remains incomplete |
| Communities | create, linked groups, participants, invites, approvals and settings | Not implemented |
| Business | business profile, catalog, collections, products, orders and cover images | Not implemented |
| Newsletters | create/update, metadata, follow, mute, posts, reactions, polls and live updates | Not implemented |
| LID / PN | mapping persistence, resolution, USync and session migration | whatsmeow has native LID store; REDX parity not established |
| Calls | call events and reject handling | Not implemented |
| History | initial/recent history sync, buffering, progress, chunk ordering and resync | Not implemented |
| REDX optimizations | offline FIFO processing, pairing handshake readiness, serialized LID mapping updates, retry caches, message edit decryption and Rust-assisted hot paths | Not ported |

## Required event parity

The current TypeScript event map in `src/Types/Events.ts` includes connection and credential changes, history sync, chats, contacts, LID mappings, presence, message upserts/updates/deletes/reactions/media updates, receipts, groups, group participant/join events, blocklist, calls, labels, newsletters, message capping, and settings updates.

The Node adapter must preserve event names, ordering, payload shape, timestamps, participant fields, error behavior, and the distinction between notify/history/retry messages. It must not emit a success-shaped event for a feature that is not implemented.

## Native Go SDK and local IPC

A first native Go SDK facade is available in `universal/sdk`, with a runnable example in `universal/examples/native-go`. It exposes session open, connect, phone pairing, text send, status, disconnect and close. The local Node sidecar protocol is JSON Lines control-only and carries an explicit `protocolVersion: 1`; the compiled CLI has integration and CI smoke coverage. This is not yet a complete Baileys-compatible SDK, and JSON Lines must not be used for large/binary media.

## Rust bridge preservation

The current package depends on `whatsapp-rust-bridge` and uses it in cryptographic / App State paths (including HKDF/MD5 helpers, App State key expansion, and LTHash anti-tampering). This is an existing REDX optimization and must not be removed as part of the Go engine work. Each Rust-backed operation must be benchmarked against the Go implementation before deciding whether to retain Rust, move an operation to Go, or provide a tested fallback.

## Authentication migration is a release blocker

Baileys auth state and whatsmeow's `store.Device` / SQL stores are different formats and cryptographic storage models. The prototype intentionally uses a separate database path. Never open the existing Baileys auth folder as a whatsmeow database or overwrite it.

Before the Node adapter can be a no-code package replacement, decide and test one of these approaches:

1. A validated migration of all identity, signed prekey, session, sender-key, app-state and LID material, if the cryptographic formats and protocol state truly permit it; or
2. A documented one-time re-pair that keeps the old Baileys auth untouched until the new engine is confirmed connected and stable.

A package swap may be source-compatible while still requiring a one-time WhatsApp relink. Do not promise otherwise without evidence.

## Release gates

- All existing REDX tests pass unchanged on the reference backend.
- New Go engine and CLI integration tests pass under the race detector.
- The compiled sidecar CLI smoke test passes, including open/status/close and protocol version validation.
- Native Go SDK example compiles and its session-store test passes.
- Every public socket method is either parity-implemented or explicitly excluded before a release candidate.
- Event snapshots match the current implementation for the same fixture.
- `.vv` workflow and View Once fanout tests pass on Android 15 and unsupported companion cases.
- Existing Chrome Ubuntu → Android reconnect/handoff behavior is validated against the actual bot plugin contract.
- Auth persistence, restore, crash recovery and clean shutdown pass.
- Media transfer tests cover large files without JSON/base64 expansion or unbounded buffering.
- Node bot fixture starts using the existing imports and socket call sites with no bot-source edits.
- Native Go SDK fixture compiles and runs against the same engine.
- RSS, CPU, reconnect latency, message latency, throughput and media peak memory are measured against the current REDX baseline and upstream whatsmeow.
- MPL-2.0 notices/source obligations are reviewed before distributing the Go engine.


## December 2 implementation additions (not a release claim)

The experimental Go transport now exposes group metadata/list/create/leave/participant changes/name/topic, online/offline and chat composing/paused presence, presence subscription, read/played receipts, and encrypted attachment download. Matching JSONL, Node client/facade, and native Go SDK entry points were added. Incoming receipt, presence, group, joined-group and history-sync event types are forwarded from whatsmeow, but their JSON payloads are not yet normalized to exact Baileys event snapshots.

Still blocked: REDX custom pairing-code protocol integration (the PBKDF2/AES helper exists but is not wired into whatsmeow's phone-linking handshake); Baileys auth-state migration (use a separate whatsmeow DB and a one-time re-pair while preserving the old auth folder); complete message operations and event parity; communities/business/newsletters/calls; exact View Once unavailable-fanout ACK/stub and .vv handoff parity; and binary streaming IPC. The Go facade remains opt-in and is not a drop-in `makeWASocket` replacement.
