# Changelog

## 7.2.4-redx.1 — 2026-12-18

Rebased RedxBaileys from upstream WhiskeySockets/Baileys 7.0.0 to 7.2.4 and re-applied the REDX layer. See MIGRATION.md before upgrading.

Upstream (inherited):
- Security fixes from 7.0.2: Noise certificate chain verification, media URL and MAC validation, link-preview SSRF protection, retry receipts only for our own messages, stanza handler isolation, libsignal log redaction, sender-key group validation.
- 7.1/7.2: socket lifecycle (`autoConnect: false`, `connect`, `disconnect`, `destroy`), durable LID mapping store, `useSqliteAuthState` and `migrateAuthState`, message-secret store, encrypted edit/poll/event handling, Boom 408/409 for query timeouts and reused ids, 812 pre-keys.
- Protobufs from `protococktail`, crypto/noise helpers from `baileys-core`, Signal from `libsignal` 7.

REDX:
- Kept: `REDXMINI` pairing code and welcome message, `androidPhone` default browser, macOS registration, RedX timeouts and caches, `readStatus`/`reactToStatus`/`sendStatus`, `checkStatusWA`, `makeInMemoryStore`, newsletter invite-URL helpers and poll votes, `newsletter.message` events, edit actor fields, View Once unavailable tagging, O(1) offline queue, live WA Web revision in `fetchLatestBaileysVersion`.
- `requestPairingCode` waits for the Noise handshake and validates custom codes.
- Ghost mode uses `globalThis.__redxGhostActiveFlag` instead of requiring a bot plugin file.
- `makeWASocket` is typed as the Node socket; the Go engine stays opt-in through `REDX_ENGINE=go`.
- `newsletterMetadata` returns upstream raw fields together with RedX flat fields.
- Removed the in-repo proto generator and the update-proto workflow.
- Added `scripts/redx-api-diff.mjs` and the RedX Mini Bot compatibility test.
- No export of 7.0.0-redx.2 was removed (273 -> 382 exports).

## 7.0.0-redx.2 — 2026-12-01

- Send a one-time REDX welcome message with the developer attribution and official channel invitation after a newly paired account completes login.
- Persist the pending welcome marker across the pairing restart and clear it before sending to prevent repeated notifications.
- Channel following remains an explicit user choice; no silent channel subscription is performed.

# 7.0.0-rc16 (2026-11-20)

- Added standalone checkStatusWA() with typed active/banned/blocked/rate-limited results and optional appeal detail lookup.
- Improved WMex parsing for JSON responses with leading binary noise and array-wrapped payloads.
- Added best-effort extraction of structured newsletter metadata from binary node trees, including channel ID, name, description, subscriber count and picture fields when present.
- Preserved rc15 protocol compatibility and existing socket APIs.

# 7.0.0-rc14 (2026-07-29)





## 7.0.0-redx.1 — 2026-12-01

- Update bundled WhatsApp Web revision to 1056491763 (upstream v7.0.0).
- Default pairing code is Redxmini; callers can still supply any 8-character code.
- Use WIN_HYBRID for Windows desktop web-subplatform registration.
- Fall back from placeholder a.whatsapp.net media URLs to mmg.whatsapp.net.
- Document optional @qadeer-xtech/rich integration for AIRich and 17 in-chat games.
- Preserve explicit View Once unavailable behavior where WhatsApp does not fan out the media.
