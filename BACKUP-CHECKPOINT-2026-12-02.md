# REDX Baileys Full Backup Checkpoint — 2026-12-02

This branch is a full Git snapshot of the REDX Baileys repository before Universal Core work begins.

## Primary baseline
- Source branch: `main`
- Baseline commit: `428229d364ca79792f5cfe85efe939097595c74f`
- Baseline commit date: 2026-12-01T18:21:04Z
- Baseline commit message: `Use uppercase REDX default pairing code`
- Baseline tree: `89a3365edcf0be17e5a9667e1424c38dd8e53475`

## Additional upgrade snapshot
- Source branch: `redx/7.0.0-redx.1-upgrade`
- Baseline commit: `56814114c4b0845b190890fbad0e7161a7d87018`
- Snapshot branch: `backup/upgrade-2026-12-02`

## Preservation requirements
- Preserve the existing .vv / View Once related behavior and tests.
- Preserve the Chrome Ubuntu → Android reconnect/handoff behavior used by the .vv workflow.
- Do not remove or rewrite existing REDX patches, pairing behavior, media handling, or compatibility APIs without tests.
- Universal Node.js and Go support must be implemented inside the library through adapters; consuming bots should not require source changes.

## Restore
To restore the exact pre-work main source, check out commit:
`428229d364ca79792f5cfe85efe939097595c74f`

This checkpoint branch is intentionally separate from `main`; no production source files were changed by creating this checkpoint.
