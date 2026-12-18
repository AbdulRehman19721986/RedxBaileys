# WhatsApp compatibility

WhatsApp does not publish its Web protocol and can change server behaviour without notice. This page records what this release was built and tested against, and what has **not** been verified.

## Protocol versions in this release

| Item | Value |
| --- | --- |
| Upstream base | WhiskeySockets/Baileys 7.2.4 (npm `latest` on 2026-12-17) |
| Bundled WhatsApp Web revision | `[2, 3000, 1058448691]` (`src/Defaults/index.ts`, `baileys-version.json`) |
| Live revision at runtime | `fetchLatestBaileysVersion()` reads the current revision from `web.whatsapp.com/sw.js` |
| Protobufs | `protococktail` ^3.1058448691 (matches the revision above) |
| Signal | `libsignal` 7 |
| Registration platform | macOS (`Mac`, 14.4.1) for non-Android browsers; `androidPhone` default browser |

## What was tested

| Area | How | Result |
| --- | --- | --- |
| Library unit and integration tests | `yarn test`, 175 suites / 2,690 tests, mocked sockets and fixtures | All pass |
| Type check, lint, build | `yarn lint`, `yarn build` | 0 errors |
| Public API vs previous RedX build | `scripts/redx-api-diff.mjs` | 0 exports removed, 109 added |
| RedX Mini Bot contract | `bot-compat.test.ts` (exports + 36 socket members) | Pass |
| RedX Mini Bot with this build | Bot `npm test`: syntax, unit tests, smoke test of 658 commands with a mocked socket, session store | Pass (4 commands time out only because external APIs are unreachable in the test sandbox) |

All of the above is **simulated**: no test in this release connected to WhatsApp.

## Not yet verified on a real device

- Pairing by code (`REDXMINI` and custom codes) and by QR against live WhatsApp servers.
- The REDX welcome message after pairing.
- View Once reception on the `androidPhone` companion.
- Status read/react/send, channel follow and channel poll votes.
- Reconnect behaviour on real network loss and on 440/401 from WhatsApp.
- Media upload and download against the live CDN.

Run these on a test number after merging and before rolling out to all sessions. `yarn test:e2e` has the upstream end-to-end harness for this (needs a test account).

## Known upstream behaviour to be aware of

- Encrypted edits from anyone other than the original author are ignored, like WhatsApp Web.
- `requestPairingCode` throws when WhatsApp refuses the request.
- A `<conflict>` stream error other than "replaced" is reported as 401 (logged out).
