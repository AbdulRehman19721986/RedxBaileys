# RedxBaileys API

RedxBaileys exposes the full upstream Baileys 7.2.4 API. Upstream documentation applies: https://baileys.wiki and the TypeDoc build (`yarn build:docs`). This page covers the REDX additions and the parts RedX Mini Bot depends on.

## REDX socket methods

```ts
const sock = makeWASocket({ auth: state })
```

| Method | Description |
| --- | --- |
| `requestPairingCode(phone, code?)` | Pair by code. `code` defaults to `REDXMINI`; must be 8 characters `A-Z0-9` (uppercased). Waits for the Noise handshake of the current connection. Throws a `Boom` if the socket is idle or destroyed, or if WhatsApp refuses. After pairing succeeds, the socket sends a one-time REDX welcome message to the paired account. |
| `readStatus(statusKey, authorJid?)` | Mark a status (`status@broadcast`) as read. `authorJid` is needed when the key has no `participant`. |
| `reactToStatus(statusKey, emoji, authorJid?)` | React to a status. |
| `sendStatus(content, options?)` | Post a status (`status@broadcast`). |
| `newsletterMetadata(type, keyOrInvite)` | `type: 'invite'` also accepts a full `https://whatsapp.com/channel/...` URL. Returns upstream raw fields plus flat `name`, `description`, `invite`, `subscribers`, `picture`... |
| `newsletterJidFromInvite(inviteOrUrl)` | Resolve a channel invite code or URL to its `@newsletter` JID. |
| `newsletterFollow(jid)` | Follow a channel (also subscribes to live updates). |
| `newsletterVotePoll(jid, serverId, optionHashes)` | Vote in a channel poll. |
| `getLIDForPN(pnJid)`, `getPNForLID(lidJid)` | Look up the LID/phone-number mapping. |

## REDX top-level exports

| Export | Description |
| --- | --- |
| `DEFAULT_PAIRING_CODE` | `'REDXMINI'` |
| `Browsers.androidPhone(name)` | `['<name>', 'Android', '15']` |
| `fetchLatestBaileysVersion(options?)` | Fetches the live WhatsApp Web revision (same as `fetchLatestWaWebVersion`) |
| `checkStatusWA(phone, options?)` | Checks whether a number is active, banned, blocked or rate-limited. Makes an HTTP request to WhatsApp. |
| `parsePhoneNumberParts(phone)` | Splits a number into country code and national number |
| `makeInMemoryStore(options?)` | Optional bounded in-memory chat/message/contact store with `bind(sock.ev)` and `loadMessage` |
| `decryptMessageEdit`, `isEncryptedMessageEdit`, `MESSAGE_EDIT_WINDOW_SECONDS` | Low-level helpers for encrypted edits |

## Events added by REDX

| Event | Payload |
| --- | --- |
| `newsletter.message` | `{ id, server_id, message }` for channel posts (used to cache channel polls) |
| `messages.update` (edits) | key also has `editActorJid`, `editActorFromMe`, `editActorPushName` |
| `messages.upsert` (View Once not fanned out) | stub message with `messageStubParameters[1] === 'view_once_unavailable'` |

## Exports and socket members RedX Mini Bot relies on

These are locked by `src/__tests__/RedX/bot-compat.test.ts`. Removing one breaks the bot.

Exports: `makeWASocket` (default too), `useMultiFileAuthState`, `fetchLatestBaileysVersion`, `fetchLatestWaWebVersion`, `makeCacheableSignalKeyStore`, `makeInMemoryStore`, `jidNormalizedUser`, `jidDecode`, `jidEncode`, `areJidsSameUser`, `isJidGroup`, `isJidBroadcast`, `isJidNewsletter`, `isLidUser`, `generateWAMessage`, `generateWAMessageContent`, `generateWAMessageFromContent`, `generateForwardMessageContent`, `prepareWAMessageMedia`, `downloadContentFromMessage`, `downloadMediaMessage`, `normalizeMessageContent`, `getContentType`, `extractMessageContent`, `delay`, `checkStatusWA`, `initAuthCreds`, `BufferJSON`, `proto`, `DisconnectReason`, `Browsers`.

Socket members: `ev`, `ws`, `authState`, `user`, `end`, `logout`, `requestPairingCode`, `sendMessage`, `relayMessage`, `readMessages`, `sendReceipt`, `sendPresenceUpdate`, `presenceSubscribe`, `groupMetadata`, `groupFetchAllParticipating`, `groupParticipantsUpdate`, `groupInviteCode`, `groupAcceptInvite`, `profilePictureUrl`, `updateProfileStatus`, `onWhatsApp`, `fetchStatus`, `updateBlockStatus`, `chatModify`, `newsletterMetadata`, `newsletterFollow`, `newsletterReactMessage`, `newsletterJidFromInvite`, `newsletterVotePoll`, `readStatus`, `reactToStatus`, `sendStatus`, `getLIDForPN`, `getPNForLID`, `signalRepository`, `waUploadToServer`.

## Disconnect codes

| Code | `DisconnectReason` | Meaning | Delete credentials? |
| --- | --- | --- | --- |
| 401 | `loggedOut` | Device unlinked (also a `<conflict>` other than "replaced") | Yes |
| 403 | `forbidden` | Account restricted | No |
| 408 | `timedOut` / `connectionLost` | Timeout or stream error without a code | No |
| 411 | `multideviceMismatch` | | No |
| 428 | `connectionClosed` | | No |
| 440 | `connectionReplaced` | Same session opened elsewhere | No (and do not reconnect in a loop) |
| 500 | `badSession` | | No |
| 503 | `unavailableService` | | No |
| 515 | `restartRequired` | Sent after pairing; reconnect immediately | No |
