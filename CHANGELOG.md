# Changelog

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
