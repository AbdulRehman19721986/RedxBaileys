# RedxBaileys architecture

RedxBaileys is a single TypeScript (ESM) package: upstream WhiskeySockets/Baileys 7.2.4 (`packages/baileys` of the upstream monorepo) plus a REDX layer. It is consumed by RedX Mini Bot as `@whiskeysockets/baileys`.

```
RedX Mini Bot (CommonJS, Node 22)
        |  require('@whiskeysockets/baileys')  -> git dependency on this repo
        v
RedxBaileys  (this package, ESM)
   Socket layers  ->  Signal (libsignal 7)  ->  Noise + binary (baileys-core WASM)
        |                                         protobufs (protococktail)
        v
WhatsApp Web multi-device servers (wss://web.whatsapp.com/ws/chat)
```

## Socket layers

`makeWASocket(config)` composes layers, each adding methods on top of the previous one (same as upstream):

| Layer | File | Adds |
| --- | --- | --- |
| core | `src/Socket/socket.ts` | WebSocket + Noise handshake, `query`, keep-alive, pairing (`requestPairingCode`), QR, lifecycle (`connect`, `disconnect`, `destroy`, `end`, `logout`) |
| chats | `src/Socket/chats.ts` | app-state sync, presence, profile, privacy, `chatModify` |
| groups | `src/Socket/groups.ts` | group metadata and admin operations |
| messages-send | `src/Socket/messages-send.ts` | `sendMessage`, `relayMessage`, receipts, media upload |
| messages-recv | `src/Socket/messages-recv.ts` | decrypt and process incoming nodes, retries, placeholders |
| newsletter | `src/Socket/newsletter.ts` | channels (newsletters) |
| business, communities | `src/Socket/business.ts`, `src/Socket/communities.ts` | catalog, communities |
| entry | `src/Socket/index.ts` | `makeWASocket`, engine selection |

## Where the REDX layer lives

| Feature | Location |
| --- | --- |
| Default pairing code `REDXMINI`, RedX tuning (timeouts, caches, `androidPhone` browser, no full history sync) | `src/Defaults/index.ts` |
| Handshake-aware pairing, welcome message flag on pair-success, `getLIDForPN`/`getPNForLID` on the socket | `src/Socket/socket.ts` |
| Pairing welcome message, `readStatus`, `reactToStatus`, `sendStatus`, ghost-mode receipt downgrade | `src/Socket/messages-send.ts` (end of the layer) |
| Ghost-mode flag for active receipts, `newsletter.message` event, View Once unavailable tagging | `src/Socket/messages-recv.ts` |
| Invite-URL support, `newsletterJidFromInvite`, `newsletterVotePoll`, tolerant metadata parsing | `src/Socket/newsletter.ts`, `src/Socket/mex.ts` |
| Edit actor fields on edits | `src/Utils/process-message.ts` |
| O(1) offline node queue | `src/Utils/offline-node-processor.ts` |
| `checkStatusWA` | `src/Utils/check-status.ts` |
| `fetchLatestBaileysVersion` (live WA Web revision) | `src/Utils/generics.ts`, `src/Utils/wa-web-version.ts` |
| `makeInMemoryStore` | `src/Store/make-in-memory-store.ts` |
| macOS platform registration | `src/Utils/validate-connection.ts` |
| `Browsers.androidPhone` | `src/Utils/browser-utils.ts` |
| Socket options (no per-message deflate, TCP no-delay) | `src/Socket/Client/websocket.ts` |
| Experimental Go engine (`REDX_ENGINE=go`) | `src/Universal/`, `universal/` |

Everything else is byte-for-byte upstream 7.2.4. Keeping the REDX layer this small is what makes future upstream merges cheap.

## Upgrading from upstream next time

1. Get the new upstream `packages/baileys` tree and the previous upstream tag RedX was based on (7.2.4 now).
2. Three-way merge per file: base = old upstream tag, ours = RedX, theirs = new upstream. Files RedX never touched can be copied as-is.
3. Resolve conflicts only in the files listed above.
4. `yarn test`, `yarn lint`, `yarn build`, then `node scripts/redx-api-diff.mjs <old-build> .` and the bot compatibility test.

## Data flow for one incoming message

1. WebSocket frame -> Noise decrypt (`baileys-core`) -> binary node decode.
2. `messages-recv` routes the node, decrypts with libsignal, and acks it.
3. `process-message` applies protocol messages (edits, revokes, reactions, history sync).
4. Events are buffered (`event-buffer`) and emitted as `messages.upsert`, `messages.update`, and so on.
5. The bot handles the event.
