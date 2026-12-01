# REDX Universal Engine — Work Checkpoint (2026-12-02)

## Repository safety
- Repository: `AbdulRehman19721986/RedxBaileys`
- Protected production baseline branch: `main`
- Full backup branch: `backup/full-2026-12-02`
- Full backup source commit: `428229d364ca79792f5cfe85efe939097595c74f`
- Upgrade snapshot branch: `backup/upgrade-2026-12-02`
- All Universal Engine changes are isolated on `feat/universal-node-go-core`.
- Do not merge this feature branch into `main` or publish it until the release gates below pass.
- REDX Mini Bot repository has not been modified.

## User requirements
- One WhatsApp protocol engine used through a Node.js SDK and a native Go SDK.
- Existing Node bot source must not need edits after the final package replacement.
- Existing Go applications should use a native Go API.
- Preserve all REDX Baileys patches, including custom pairing code, Android 15 / View Once behavior, and the browser/session handoff used by the bot's .vv workflow.
- Keep the bot architecture unchanged; all engine and adapter complexity stays inside the library.
- Keep the existing Rust bridge where it improves crypto/App State hot paths; benchmark before replacing it.

## Current implementation
- Added an isolated Go module under `universal/`, pinned to whatsmeow revision `189ca997a8a88e0ae1b8849164a953993a8053ea`.
- Added SQLite-backed Go session storage and a Go client wrapper.
- Added a JSON Lines sidecar process supporting open, connect, phone pairing, text send, status, disconnect, and close; its input/output are injectable for CLI integration tests.
- Added Node `GoEngineClient` process adapter and exported it from the package entry point.
- Added a basic incoming message event envelope with View Once, View Once V2 and View Once V2 Extension flags.
- Configured the Go engine's shared whatsmeow device profile to match REDX's Android-phone companion registration profile; initialization is guarded by sync.Once for concurrent sessions.
- Added tests for persistent session DB creation, Android companion profile and View Once flag forwarding.
- Added a bounded 64-event FIFO and dedicated delivery worker so slow stdout/IPC consumers do not block the protocol callback path; queue backpressure preserves events and shutdown drains queued events.
- Bounded each per-session SQLite database/sql connection pool to one connection to avoid an unbounded idle pool per session.
- Added an ordered-drain regression test and an event-queue allocation benchmark; CI now includes the benchmark step.
- Expanded the architecture contract around low-RAM, latency, heap profiling, byte-weighted backpressure, and binary media transport. No performance multiplier or RAM target is claimed without measurements.
- Added API parity inventory, architecture, README preview and third-party license notice.
- Added GitHub Actions checks for Go and Node builds, Go race detection, coverage, vet, event-queue benchmark, compiled CLI smoke test, and TypeScript package build.
- Added an initial native Go SDK facade under universal/sdk and a runnable example under universal/examples/native-go.
- Added explicit protocolVersion: 1 negotiation to the local JSONL IPC protocol; the Node adapter rejects incompatible sidecar frames and fails pending requests rather than leaving them to time out.
- Existing `makeWASocket` remains unchanged and is still the production default.

## Verification
- Node TypeScript package build passed on multiple earlier workflow runs, including the complete run 46773539807.
- Complete workflow run 46773539807 passed Node adapter build, Go tests, vet, event-queue benchmark and sidecar build for the CLI integration baseline.
- Expanded run 46774124522 was cancelled by a subsequent push before its race/coverage/compiled-CLI checks completed.
- Latest run 46774263787 targets commit f158dade0c6ae7cdd2954406441753a3364afd16 and includes the expanded CI suite; it was pending at the last check with no jobs assigned yet.
- Do not claim the newest native SDK, protocol-version, race-detector, coverage or compiled-CLI smoke checks pass until run 46774263787 completes.
- CI passing is code/build verification only, not evidence of live WhatsApp account parity or performance improvements.

## Known blockers — do not let users test production bot yet
1. REDX custom pairing code (default `REDXMINI`, uppercase normalization and custom-code argument) is not ported into the Go engine. Current whatsmeow phone pairing generates its own code.
2. Full View Once parity is not complete: Android companion profile and event flags are mapped, but exact unavailable-fanout ACK/stub behavior and the bot-side .vv handoff still need parity tests.
3. Baileys auth state and whatsmeow SQL/device stores are not byte-compatible. A safe migration or one-time re-pair plan is required; never point the Go engine at the existing Baileys auth directory.
4. The Node sidecar adapter is experimental and is not a drop-in `makeWASocket` replacement yet.
5. Media upload/download, message edits/deletes/reactions/polls/receipts/retries, groups, communities, business APIs, newsletters, history sync, app-state sync, LID/PN behavior, calls and complete event compatibility are not ported.
6. Node sidecar binary packaging and cross-platform release distribution are not implemented.
7. Benchmarking against the current REDX and upstream whatsmeow has not been performed.
8. MPL-2.0 compliance must be reviewed before distributing the Go engine; preserve upstream notices and source availability obligations.

## Next steps
1. Verify expanded CI run 46774124522, including race detector, coverage and compiled CLI smoke test.
2. Expand native Go SDK and protocol integration fixtures after the current CI gate passes.
3. Design a legal/maintainable whatsmeow fork or patch path for REDX custom pairing code and Android/View Once protocol parity.
4. Implement binary-safe media transport; do not base64 large media through JSON.
5. Port Baileys API/event surface in layers and add fixture-based parity tests.
6. Implement safe auth migration/re-pair and multi-session persistence.
7. Build Node adapter behind a compatibility layer while leaving current TypeScript engine as rollback backend.
8. Run existing REDX tests unchanged, Node bot fixture without source edits, Go SDK fixture, live test-account checks and performance benchmarks.
9. Only after all gates pass, open a reviewed PR and provide a bot-test package.

## Important source locations
- Architecture: `docs/UNIVERSAL-ENGINE-ARCHITECTURE.md`
- API parity: `docs/BAILEYS-API-PARITY.md`
- Go engine: `universal/engine/client.go`
- Sidecar: `universal/cmd/redx-engine/main.go`
- Node adapter: `src/Universal/GoEngineClient.ts`
- Go tests: `universal/engine/client_test.go`


## Expanded Go-first backend goal
- User clarified that the target is not only a Go WhatsApp connection engine: inbound message handling, outbound message handling, session connect/reconnect, and protocol-backed WhatsApp APIs should also move into Go for lower RAM and latency.
- Added docs/GO-FIRST-BACKEND-MIGRATION.md describing target architecture, module priorities, Node compatibility SDK, native Go SDK, binary IPC, compatibility gates and reproducible performance benchmarks.
- This is a staged migration. The existing TypeScript makeWASocket remains the production implementation until full API/event/session parity is proven. The current Go sidecar is still only a small control-plane prototype.


## Latest batch additions (2026-12-02)
- CLI test seam: run(io.Reader, io.Writer) now enables deterministic JSONL integration tests without launching a real WhatsApp connection.
- CLI integration coverage: open/status/close lifecycle, malformed JSON, missing session, unknown method and unsupported IPC protocol version.
- Native Go SDK: sdk.NewClient, Connect, PairPhone, SendText, Status, Disconnect and Close; includes persistent-session test and example program.
- Versioned IPC: requests and responses carry protocol version 1; Node SDK includes the version and rejects incompatible frames.
- CI expanded with go test -race ./..., go test -cover ./..., and an executable sidecar smoke test after build.
- These are foundational SDK/CLI improvements only. Rich message builders, buttons/lists/polls, media transport, full event/API parity, custom REDX pairing integration and View Once .vv parity remain incomplete.
