# Security report: 7.2.4-redx.1

Scope: the RedxBaileys library. RedX Mini Bot has its own report in its repository. Date: 2026-12-18.

## Fixed by moving to upstream 7.2.4

RedX was based on upstream 7.0.0 and did not have these fixes (upstream commits between v7.0.0 and v7.0.2, for example `81b63ef5`, `ba53965a`, `d45c0f3f`, `bff9c116`, `34494bfd`, `d1f5aa9f`, `fa42d535`):

| Issue | Where it is fixed now |
| --- | --- |
| Noise certificate chain not verified (the result of `Curve.verify` was ignored), so a man-in-the-middle certificate would be accepted | `src/Utils/noise-handler.ts` verifies root -> intermediate -> leaf and fails the handshake otherwise |
| Media URL and MAC not validated before download/decrypt | `src/Utils/messages-media.ts` |
| Link previews could fetch loopback, private and link-local addresses (SSRF) | `src/Utils/link-preview.ts` blocks non-public ranges |
| Retry receipts answered for messages this device did not send | `src/Socket/messages-recv.ts` |
| A throwing stanza handler could break the receive loop | stanza handlers are isolated upstream |
| libsignal logged key material at debug level | log redaction in the Signal layer |
| Sender key distribution messages were not checked against the group they claimed | Signal layer validates the group id |
| Credential headers forwarded on cross-host media redirects and link-preview redirects | dropped or scoped to their origin |
| `Curve.verify` result ignored in crypto helpers | the result is returned and checked |

## REDX code reviewed in this release

| Finding | Action |
| --- | --- |
| Ghost mode `require()`d `../../../plugins/ghostmode` from inside the library: a path outside the package, resolved relative to wherever the package is installed | Removed. Ghost mode now reads `globalThis.__redxGhostActiveFlag`. |
| RedX tests expected encrypted edits from a different sender to be applied | Upstream rejects edits from non-authors (WhatsApp Web behaviour). The tests now assert that forged edits are ignored. |
| `requestPairingCode` could send the code before the Noise handshake completed | Waits for the handshake of the current connection; validates the custom code format. |
| Duplicate RedX status handler alongside upstream's | Removed; one code path handles status stanzas. |

No protocol security or encryption was removed or weakened for speed. RedX's tuning only changes timeouts, cache lifetimes and socket options.

## Dependencies

- `yarn npm audit --recursive --environment production`: **no advisories** for runtime dependencies.
- Development-only dependencies (TypeDoc, Jest, release tooling) still report advisories (for example `tar`, `handlebars`, `undici`, `cross-spawn`). They are not installed for consumers of the package and are not shipped in `lib/`. The existing `resolutions` security pins were kept.
- New runtime dependencies `protococktail`, `baileys-core` and `libsignal` 7 are the ones upstream 7.2.4 uses, from npm, with no install scripts.

## Credentials

The library never logs credentials. Keep auth folders or SQLite files out of git and out of public storage. The `NOISE_ROOT_PUBLIC_KEY` and `ADV_SECRET_KEY` environment variables exist only for the test harness; setting them in production would let a fake server impersonate WhatsApp.

## Reporting a vulnerability

See [SECURITY.md](SECURITY.md).
