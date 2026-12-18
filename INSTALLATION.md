# Installing RedxBaileys

## Requirements

- Node.js 20 or newer (`engine-requirements.js` stops the install on older versions).
- For development: Corepack-managed Yarn 4 (the repo pins it in `packageManager`).

## As a dependency

From GitHub, pinned to a commit (recommended, this is what RedX Mini Bot does):

```json
{
  "dependencies": {
    "@whiskeysockets/baileys": "git+https://github.com/AbdulRehman19721986/RedxBaileys.git#<commit>"
  }
}
```

The alias keeps `require('@whiskeysockets/baileys')` working in existing code. npm clones the repo and runs `prepare`, which builds `lib/` with TypeScript, so the first install takes about a minute.

Notes:

- Keep `git+https://` in `package-lock.json`. npm may rewrite it to `git+ssh://`, which fails on hosts without SSH keys.
- The package declares `better-sqlite3` (`^11 || ^12.11.1`) as an optional peer for `useSqliteAuthState`. If your app pins a different major, install with `legacy-peer-deps` or align the version.

## For development

```bash
git clone https://github.com/AbdulRehman19721986/RedxBaileys.git
cd RedxBaileys
corepack enable
yarn install --immutable
yarn build
yarn test
yarn lint
```

If `repo.yarnpkg.com` is blocked on your network, set `COREPACK_NPM_REGISTRY=https://registry.npmjs.org` before running Yarn.

## Checks before publishing a build

| Command | What it checks |
| --- | --- |
| `yarn test` | 175 Jest suites, about 2,700 tests (all simulated, no WhatsApp connection) |
| `yarn lint` | `tsc` + ESLint (must have 0 errors) |
| `yarn build` | Emits `lib/` |
| `node scripts/redx-api-diff.mjs <old> .` | No export removed or changed |
| `yarn test:e2e` | Real WhatsApp end-to-end tests; needs a test account and is not run in CI |
