# Configuring RedxBaileys

All options are passed to `makeWASocket(config)`. Anything you leave out uses the defaults in `src/Defaults/index.ts`.

## REDX defaults (differ from upstream)

| Option | RedX default | Upstream default | Why |
| --- | --- | --- | --- |
| `browser` | `Browsers.androidPhone('Chrome')` | macOS | WhatsApp only fans out View Once media to Android companions |
| `syncFullHistory` | `false` | `true` | Bots do not need full history; saves memory and startup time |
| `shouldSyncHistoryMessage` | only `RECENT` and `PUSH_NAME` chunks | all | Same reason |
| `connectTimeoutMs` | 15 s | 20 s | Fail fast and let the caller reconnect |
| `keepAliveIntervalMs` | 20 s | 30 s | Detect dead connections sooner on mobile networks |
| `defaultQueryTimeoutMs` | 30 s | 60 s | |
| `retryRequestDelayMs` | 150 ms | 250 ms | |
| `DEFAULT_CACHE_TTLS` signal store and user devices | 15 min | 5 min | Fewer key-store and USync lookups |
| `transactionOpts.delayBetweenTriesMs` | 2 s | 3 s | |
| Pairing code | `REDXMINI` | random | REDX branding; any 8-character `A-Z0-9` code can be passed |

## Common options

```ts
import makeWASocket, { Browsers, useMultiFileAuthState, fetchLatestBaileysVersion } from '@whiskeysockets/baileys'

const { state, saveCreds } = await useMultiFileAuthState('./auth/123')
const { version } = await fetchLatestBaileysVersion()

const sock = makeWASocket({
  auth: state,
  version,
  browser: Browsers.androidPhone('Chrome'),
  getMessage: async key => myStore.load(key), // return undefined if unknown
  logger, // pino-compatible
})
sock.ev.on('creds.update', saveCreds)
```

- `getMessage` is used to answer retry receipts. Return `undefined` when you do not have the message; never return an empty placeholder message, because it would be re-sent to the recipient.
- `autoConnect: false` with `reconnect: ReconnectPolicy` uses upstream's built-in reconnect loop (`src/Utils/reconnect.ts`). RedX Mini Bot keeps its own policy instead.

## Environment variables read by the library

| Variable | Default | Effect |
| --- | --- | --- |
| `REDX_ENGINE` | `node` | `go` selects the experimental Go engine (returns a Promise, separate SQLite session, needs a relink) |
| `REDX_ENGINE_PATH` | bundled | Path to the `redx-engine` binary for the Go engine |
| `REDX_GO_DATABASE_PATH` | `./auth_go.sqlite` | Go engine session database |
| `REDX_GO_SESSION_ID` | `default` | Go engine session id |
| `SOCKET_URL` | WhatsApp default | Override the WebSocket URL (testing only) |
| `NOISE_ROOT_PUBLIC_KEY`, `ADV_SECRET_KEY` | built-in | Test-harness overrides used by the e2e/mock server. Do not set in production. |
| `DEBUG_EDIT` | unset | Test-only logging in the edit tests |

## Ghost mode

Set `globalThis.__redxGhostActiveFlag = true` to send `inactive` instead of delivery/read receipts and to stop sending active receipts. Set it back to `false` to restore normal receipts.
