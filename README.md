<h1 align="center">
  <img alt="RedxBaileys logo" src="https://raw.githubusercontent.com/WhiskeySockets/Baileys/refs/heads/master/Media/logo.png" height="75"/>
</h1>

<div align="center">

# RedxBaileys — v7.2.4-redx.1

**REDX-maintained Baileys WebSocket library, based on [@WhiskeySockets/Baileys](https://github.com/WhiskeySockets/Baileys).**

Maintained by **Abdul Rehman Rajpoot**

</div>

---

## What is RedxBaileys?

RedxBaileys is a patched fork of the Baileys WebSocket library for WhatsApp Web.  
It carries targeted compatibility fixes for recent WhatsApp Web protocol changes. WhatsApp may change server-side behavior without notice, so compatibility is not guaranteed for every account or message type.

---

## What's new in 7.2.4-redx.1

RedxBaileys is now built on **upstream WhiskeySockets/Baileys 7.2.4** (it was on 7.0.0), with every REDX feature re-applied on top. That brings in about 980 upstream commits, including the 7.0.2 security fixes, the new socket lifecycle, the durable LID mapping store, SQLite auth state and protobufs from `protococktail`.

What stays the same for RedX users:

- Default pairing code `REDXMINI`, custom 8-character codes, and the one-time REDX welcome message after pairing.
- `Browsers.androidPhone` default (View Once fan-out), macOS platform registration, RedX socket tuning.
- `readStatus`, `reactToStatus`, `sendStatus`, `checkStatusWA`, `makeInMemoryStore`, newsletter invite-link helpers (`newsletterJidFromInvite`, `newsletterVotePoll`), ghost-mode receipts, `newsletter.message` events and editActor fields on edits.
- No export of the previous release was removed (273 exports before, 382 now); `src/__tests__/RedX/bot-compat.test.ts` locks in what RedX Mini Bot uses.

Read before upgrading: [MIGRATION.md](MIGRATION.md). Other docs: [ARCHITECTURE.md](ARCHITECTURE.md), [INSTALLATION.md](INSTALLATION.md), [CONFIGURATION.md](CONFIGURATION.md), [API.md](API.md), [WHATSAPP_COMPATIBILITY.md](WHATSAPP_COMPATIBILITY.md), [PERFORMANCE_REPORT.md](PERFORMANCE_REPORT.md), [SECURITY_REPORT.md](SECURITY_REPORT.md), [CHANGELOG.md](CHANGELOG.md).

The sections below describe earlier REDX releases and are kept for reference.

---

## ✅ Fixes in v7.0.0-rc16

### 1. `Platform.WEB` → `Platform.MACOS` (Critical)
**File:** `src/Utils/validate-connection.ts`

WhatsApp's November 2026 update began rejecting connections that identify as `Platform.WEB`. Non-Android companions now must use `Platform.MACOS`.

- `platform` field: `WEB` → `MACOS`
- `osVersion`: `'0.1'` → `'14.4.1'` (realistic macOS version)
- `device`: `'Desktop'` → `'Mac'`
- `osBuildNumber`: `'0.1'` → `'23E224'` (realistic macOS build)

---

### 2. Default Browser Changed to `androidPhone` (View-Once Fix)
**File:** `src/Defaults/index.ts`

Default browser changed from `Browsers.macOS('Chrome')` to `Browsers.androidPhone('Chrome')`.

WhatsApp only fanouts view-once messages to Android companions. Using `androidPhone` as default means view-once messages are received properly out of the box — no config needed.

---

### 3. New `Browsers.androidPhone` Added
**File:** `src/Utils/browser-utils.ts`  
**File:** `src/Types/index.ts`

Added a new `androidPhone` browser variant:
```ts
Browsers.androidPhone('Chrome') // → ['Chrome', 'Android', '15']
```
Registers as Android 15 companion. Use this explicitly if you override the browser config and still need view-once support.

---

### 4. `view_once_unavailable_fanout` Handled Gracefully
**File:** `src/Socket/messages-recv.ts`

Previously, `view_once_unavailable_fanout` messages were silently dropped with no event emitted. Now:
- A stub message is emitted with `messageStubParameters` containing `'view_once_unavailable'`
- Your app can display a "View once: unavailable" placeholder to the user
- Message is properly ACK'd to WhatsApp

---

### 5. `fetchLatestBaileysVersion` Now Uses Live WA Version
**File:** `src/Utils/generics.ts`

`fetchLatestBaileysVersion` previously fetched from GitHub (slow, often stale by days).  
Now delegates directly to `fetchLatestWaWebVersion`, which queries the live WhatsApp Web service worker (`sw.js`) for the real current version.

- Faster connection startup
- Always gets the actual current WA version
- Chrome user-agent updated to **136** to bypass WA anti-bot detection

---

### 6. npm Package Identity

`redxbailays-v1` is the independent npm package name for this fork. It is not the official upstream `@whiskeysockets/baileys` package. Update your dependency and import name when switching to this fork.

---

## Install

### From npm (recommended)
```bash
npm install redxbailays-v1
```

### From GitHub
```bash
npm install github:AbdulRehman19721986/RedxBaileys
```

### In your `package.json`
```json
"redxbailays-v1": "^7.0.0-rc16"
```

---

## Quick Start

```ts
import makeWASocket, { Browsers, useMultiFileAuthState } from 'redxbailays-v1'

const { state, saveCreds } = await useMultiFileAuthState('auth')

const sock = makeWASocket({
    auth: state,
    // androidPhone is the default — view-once works out of the box
    // override only if needed:
    // browser: Browsers.androidPhone('Chrome')
})

sock.ev.on('creds.update', saveCreds)
```

---

## Disclaimer

This project is not affiliated with, associated with, authorized by, or endorsed by WhatsApp or Meta.  
"WhatsApp" and related marks are registered trademarks of their respective owners.  
Use responsibly and in accordance with WhatsApp's Terms of Service.

---

<div align="center">

**RedxBaileys v7.0.0-rc16** — Maintained by Abdul Rehman Rajpoot  
Based on [WhiskeySockets/Baileys](https://github.com/WhiskeySockets/Baileys)

</div>

## November 2026 compatibility and performance updates

- The bundled WhatsApp Web fallback revision is synchronized to `2.3000.1054660005`, published by the upstream automated version-update PR on 15 November 2026. Runtime version discovery still checks `https://web.whatsapp.com/sw.js` and uses the bundled revision only when live discovery fails.
- Encrypted WhatsApp `MESSAGE_EDIT` envelopes are authenticated and decrypted into `messages.update` events when the original message is available through `getMessage` with its `messageContextInfo.messageSecret` intact. The application message store must preserve that field.
- Legacy `MESSAGE_EDIT` events without a target message ID are logged and skipped rather than being emitted with an incorrect message key.
- A view-once fanout explicitly marked unavailable on a non-Android companion is acknowledged and surfaced as an unavailable stub; the library no longer issues an additional placeholder resend for that known-unavailable case.
- PN↔LID mapping updates are serialized and unchanged mappings are a fast no-op. Forced Signal-session refresh is limited to new or changed mappings; known LIDs use normal session validation.
- Offline stanza backlogs use a head-index FIFO queue to avoid repeated `Array.shift()` reindexing while retaining ordered processing and event-loop yielding.

These changes target specific compatibility and hot-path issues. Actual throughput still depends on network latency, server-side WhatsApp behavior, host resources, and the application-provided message store.

## Safe API parity and built-in feature overview

RedxBaileys implements the useful WhatsApp multi-device APIs from the reference package without depending on or embedding `@rakku-kun/baileys`.

### Pairing, identity and LID/JID helpers

- Pairing code: `sock.requestPairingCode(phoneNumber)`; custom REDX code: `sock.requestPairingCode(phoneNumber, 'REDXMINI')`
- Check numbers: `sock.onWhatsApp(phoneNumber)`
- Resolve PN to LID: `await sock.getLIDForPN('923000000000@s.whatsapp.net')`
- Resolve LID to PN: `await sock.getPNForLID('123456789@lid')`
- JID helpers: `jidEncode`, `jidDecode`, `jidNormalizedUser`, `isJidGroup`, `isJidNewsletter`, and related helpers are exported from the package.

### Messages, media and account operations

The socket includes message sending and media upload/download, forwarding, edit/delete, view-once, reactions, polls, receipts/read state, presence, profile picture/status/name updates, status lookup, business profile lookup, blocklist actions, chat modifications, disappearing messages, call events and call rejection.

### Groups, communities and newsletters

Group APIs include metadata, creation, participant updates, subject/description, invite links, settings, disappearing mode and join-approval requests. Community and newsletter sockets provide their respective metadata, management, follow/unfollow, mute/unmute, reactions and message operations.

### Optional in-memory store

The optional store collects chat, contact and message events, keeps a bounded message history per chat (1000 by default), supports message lookup for retry/decryption flows, and can read/write a JSON snapshot. It is not enabled automatically; bind it explicitly.

```ts
import makeWASocket, { makeInMemoryStore, useMultiFileAuthState } from 'redxbailays-v1'

const store = makeInMemoryStore({ maxMessagesPerChat: 1000 })
store.readFromFile('./baileys_store.json')

const { state, saveCreds } = await useMultiFileAuthState('./auth')

const sock = makeWASocket({
  auth: state,
  getMessage: async key => {
    if (!key.remoteJid || !key.id) return undefined
    return store.loadMessage(key.remoteJid, key.id)?.message
  }
})

store.bind(sock.ev)
sock.ev.on('creds.update', saveCreds)

// Optional periodic snapshot; synchronous disk I/O is kept outside message handlers.
const storeSnapshot = setInterval(() => store.writeToFile('./baileys_store.json'), 10_000)
storeSnapshot.unref?.()

// Call this during your own graceful shutdown handler.
const saveStore = () => {
  clearInterval(storeSnapshot)
  store.writeToFile('./baileys_store.json')
  store.close()
}
```

For large production histories, use a database-backed message store instead of keeping unbounded history in process memory. The built-in store is intentionally bounded and optional.


## StableBail-compatible additions in rc16

- `checkStatusWA(number, options?)` provides a best-effort registration status signal (`active`, `banned`, `blocked`, `rate_limited`, or `error`) without connecting your bot account. WhatsApp may rate-limit or change this undocumented endpoint; it is not an official ban-verification API.
- WMex responses are parsed more defensively, including JSON embedded after binary prefixes.
- Newsletter metadata can be recovered from structured binary-node fields when the server returns a binary response. Opaque payloads with no decodable field boundaries fall back to channel-ID recovery rather than fabricated metadata.

Example:

```ts
import { checkStatusWA } from 'redxbailays-v1'

const result = await checkStatusWA('923001234567')
console.log(result.status, result.isBanned)
```


## REDX additions — 7.0.0-redx.1

Maintained by **Abdul Rehman Rajpoot**. This package preserves the upstream MIT license and required WhiskeySockets attribution.

### Default pairing code

The default custom pairing code is **`Redxmini`** (exactly 8 characters). You can override it per connection:

```ts
const code = await sock.requestPairingCode(phoneNumber) // Redxmini
// or
const code = await sock.requestPairingCode(phoneNumber, 'MyCode12')
```

Custom codes must be exactly 8 characters. Pairing still uses WhatsApp's normal linked-device flow.

### View Once compatibility

The default companion browser is Android 15 mode. WhatsApp controls whether View Once content is fanned out to a linked device; this library cannot recover media that WhatsApp withholds or a quoted message whose media key is empty. On unsupported companion/account combinations, REDX emits an explicit `view_once_unavailable` stub instead of pretending the media can be downloaded. Re-pairing may be required when changing companion platform, and WhatsApp Business account behavior can differ.

### Rich messages and 17 in-chat games

The games and AIRich toolkit are an optional companion package, not part of the WhatsApp wire protocol. Install it in your bot project:

```bash
npm install @qadeer-xtech/rich
```

Then use the socket created by REDX Baileys:

```ts
import { sendArcade, listText } from '@qadeer-xtech/rich/games'

await sendArcade(sock, jid, 'all', { prefix: '.' })
await sock.sendMessage(jid, { text: listText('.') })
```

Available packs: `classic`, `action`, `puzzle`, and `all`. Rich screens require a WhatsApp client that supports the rich message view; keep a normal text fallback in your bot.

### WhatsApp Web protocol revision

The bundled client revision is updated to `1056491763`, matching the upstream Baileys v7.0.0 release published on 1 December 2026. The Windows desktop web-subplatform now uses `WIN_HYBRID`, and media URLs using the placeholder host `a.whatsapp.net` fall back to the valid default media CDN when a direct path is present.


## Universal Engine preview (experimental)

The isolated Go engine proof of concept is under `universal/`. It is not yet the default socket implementation.

The Node process adapter is exported as `GoEngineClient` for integration and parity testing:

```ts
import { GoEngineClient } from 'redxbailays-v1'

const engine = new GoEngineClient({
  databasePath: './redx-sessions/account.db',
  binaryPath: process.env.REDX_ENGINE_PATH
})

engine.on('connection.update', update => console.log(update))
engine.on('messages.upsert', update => console.log(update))

await engine.open()
await engine.connect()
await engine.sendText('923001234567@s.whatsapp.net', 'Hello from REDX')
// Rich RPCs are also exposed by the Node adapter:
await engine.sendMedia('923001234567@s.whatsapp.net', { mimetype: 'image/jpeg', data: '<base64>' })
await engine.sendButton('923001234567@s.whatsapp.net', { /* Go ButtonOptions fields */ })
await engine.sendPoll('923001234567@s.whatsapp.net', { /* Go PollOptions fields */ })
await engine.sendLocation('923001234567@s.whatsapp.net', { /* Go LocationOptions fields */ })
await engine.sendContact('923001234567@s.whatsapp.net', [{ /* Go Contact fields */ }])
await engine.close()
```

Build the sidecar with `npm run build:universal`. The Go JSONL engine and Node client now expose text, media, button, poll, location, and contact RPCs, plus status, connection, pairing and incoming-message event envelopes.

**Production safety:** Go compatibility is in progress. Set `REDX_ENGINE=go` to select the Go socket; the default remains `REDX_ENGINE=node` until CI and live WhatsApp validation are complete. CI will verify the compatibility surface. The Go engine uses its own SQLite database (`REDX_GO_DATABASE_PATH`, default `./auth_go.sqlite`) and never opens, overwrites, or deletes the existing Node Baileys `auth_info` folder. The first Go switch requires a one-time QR/device relink because Baileys auth and whatsmeow SQLite formats are different.

### Experimental Go socket facade (explicit opt-in)

The experimental Go transport is available separately as `makeGoEngineSocket`. It does **not** replace `makeWASocket`, and it does not accept Baileys `auth` state. It currently exposes a small EventEmitter-backed facade and text-only `sendMessage`:

```ts
import { makeGoEngineSocket } from 'redxbailays-v1'

const sock = await makeGoEngineSocket({
  databasePath: './redx-go-session.sqlite',
  binaryPath: './redx-engine',
  sessionId: 'primary'
})
await sock.sendMessage('1234567890@s.whatsapp.net', { text: 'Hello from REDX Go' })
sock.ev.on('connection.update', update => console.log(update))
```

The package entry point selects the backend using `REDX_ENGINE`: `node` (default) keeps the existing Node socket; `go` asynchronously initializes the Go socket and returns a Promise. Set `REDX_GO_DATABASE_PATH=./auth_go.sqlite` to choose the separate SQLite session path. The old Node auth directory is preserved as a backup. The first Go pairing requires a one-time QR/device relink.

### Go socket facade: current supported message surface

The opt-in `makeGoEngineSocket()` facade forwards every event emitted by the Go sidecar (including future event names), and exposes `connect()`, `keepAlive()`, `status()`, `end()`, and `close()`. Its `sendMessage(jid, content)` currently maps text, image/video/audio/document (local file path or in-memory bytes), location, poll, contact cards, and legacy response buttons to the Go RPC methods.

Remote media URLs are not fetched by the Go engine; pass a local `path` or `data`. `logout()` deliberately reports unsupported rather than pretending that closing the process logs the WhatsApp device out. Go compatibility is in progress; CI will verify the adapter. Node remains the default backend until verification is complete.


### Additional experimental Go APIs

The Go SDK and local sidecar also expose group metadata/list/create/leave/member changes, group subject/description changes, online/offline and composing/paused presence, presence subscriptions, read/played receipts, and encrypted attachment download. The Node Go socket facade provides corresponding Baileys-style method names for this subset. For large outgoing media, pass a local file `path`; in-memory JSONL media is capped at 1 MiB. Downloaded attachments are returned through a short-lived local temp file, then read and removed by the SDK.

These methods are an initial subset, not full Baileys parity. Incoming event payloads are forwarded but not yet normalized to exact Baileys snapshots. Custom REDX pairing-code handshake parity and broader Baileys APIs remain under development; CI will verify this compatibility adapter. Existing Baileys auth remains untouched; Go uses its own SQLite session and requires a separate one-time re-pair.
