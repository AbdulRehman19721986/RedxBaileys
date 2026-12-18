# Migrating to RedxBaileys 7.2.4-redx.1

This release moves RedxBaileys from upstream WhiskeySockets/Baileys **7.0.0** to **7.2.4** and re-applies the REDX features on top. Most RedX code keeps working without changes; this page lists what can affect you.

## Requirements

- Node.js 20 or newer (unchanged). RedX Mini Bot runs on Node 22.
- ESM package. CommonJS callers keep using `require()`; Node 20.19+/22 load ESM through `require(esm)`, which is how RedX Mini Bot uses it.

## Installing from git

The package builds itself on install (`prepare` runs `tsc`), so a git dependency still works:

```json
"@whiskeysockets/baileys": "git+https://github.com/AbdulRehman19721986/RedxBaileys.git#<commit>"
```

Use `git+https`, not `git+ssh`, so servers without SSH keys can install. npm sometimes rewrites the lockfile entry to `git+ssh://`; change it back.

## New runtime dependencies

| Package | Why |
| --- | --- |
| `protococktail` | WhatsApp protobufs. `WAProto/index.js` now re-exports `proto` from it. |
| `baileys-core` | Noise, crypto and binary helpers (Rust compiled to WASM, no install script). |
| `libsignal` 7 | Signal protocol (MIT rewrite) used by upstream 7.2. |

The in-repo proto generator (`WAProto/WAProto.proto`, `GenerateStatics.sh`, `proto-extract/`) and the `update-proto` workflow are gone. To get newer protobufs, run `yarn up protococktail`.

## Behaviour changes inherited from upstream 7.1 and 7.2

These come from upstream, not from REDX, and apply to every Baileys 7.2 user.

| Area | Before (7.0.0) | Now (7.2.4) | What to do |
| --- | --- | --- | --- |
| Query timeouts | Generic error | `Boom` with status 408; a reused query id gives 409 | Branch on `error.output.statusCode` if you parse errors. |
| Stream errors | Mixed codes | 440 = connection replaced, 401 = logged out (also `<conflict>` other than replaced), 408 = stream error without code | Treat only 401 as "delete credentials". Do not auto-reconnect forever on 440. |
| `requestPairingCode` | Could resolve even if WhatsApp refused | Throws when WhatsApp refuses or the socket is idle/destroyed | Wrap in `try/catch` and show the error. |
| Lifecycle | Socket connects on creation | Still the default; `autoConnect: false` plus `connect()`, `disconnect()`, `destroy()` are available | Optional. |
| Auth state | `useMultiFileAuthState` | Still exported but deprecated upstream; `useSqliteAuthState` and `migrateAuthState` added | Keep multi-file for now; plan a move to SQLite. |
| Edits | RedX applied edits from any sender | Encrypted edits from anyone other than the original author are ignored, matching WhatsApp Web | Nothing, unless you relied on forged edits being applied. |
| Pre-keys | Smaller batch | 812 pre-keys uploaded | Nothing. |
| Message secrets | Not stored | New `message-secret` key type in the key store | Custom key stores must accept unknown key types (multi-file and SQLite already do). |

## REDX-specific changes

- `makeWASocket` is now typed as returning the Node socket. `REDX_ENGINE=go` still selects the experimental Go engine at runtime, exactly as before; only the TypeScript type changed. This removed the union-type errors that broke two test suites on main.
- `requestPairingCode` waits for the Noise handshake of the current connection before sending the code, instead of racing it. Custom codes must be 8 characters, `A-Z` and `0-9` (lowercase is uppercased). Default is still `REDXMINI`.
- Ghost mode no longer tries to `require()` `../../../plugins/ghostmode` from inside the library. In the ESM build that `require` could never succeed, so only the global flag ever worked; behaviour is unchanged. Set `globalThis.__redxGhostActiveFlag = true` to downgrade delivery/read receipts at the library level. RedX Mini Bot implements ghost mode in its own plugin and does not set the flag.
- RedX's own `CB:status` handler was removed because upstream now handles status stanzas. `readStatus`, `reactToStatus` and `sendStatus` are unchanged.
- `newsletterMetadata` returns upstream's raw fields (`state`, `thread_metadata`, `viewer_metadata`) merged with RedX's flat fields (`name`, `invite`, `subscribers`, ...). Both old and new XWA data paths are accepted.
- Edit events (`messages.update` from `messageEdit`) carry `editActorJid`, `editActorFromMe`, `editActorPushName` in the key.
- `view_once_unavailable_fanout` placeholders are still delivered as an upsert with `messageStubParameters = [..., 'view_once_unavailable']`.

## Removed tests

Four RedX tests that exercised code paths upstream replaced were removed (`sender-key-state-regression`, `bigint-validation`, `proto-tojson-long`, `auth-utils-cache-performance`). Three RedX edit tests that expected forged edits to be applied were replaced by protocol-correct tests.

## Checking your own code

```bash
yarn build
node scripts/redx-api-diff.mjs <path-to-old-build> .
```

It fails if an export disappears or changes type.

## Rolling back

Point your dependency back at the previous commit (`68ae9841e8f1725b7a288ed7ed5af32f94509235`). The multi-file auth layout uses the same file naming; 7.2 only adds new key types (for example `message-secret-*`), which the old version ignores. This rollback path has not been tested against a live WhatsApp account, so back up the auth folder first. If you moved to `useSqliteAuthState`, keep a copy of the old auth folder before migrating.
