#!/usr/bin/env node
/**
 * Compare the runtime exports of two built copies of this package.
 *
 *   node scripts/redx-api-diff.mjs <old-package-dir> <new-package-dir>
 *
 * Each directory must contain a built `lib/index.js` (run `yarn build`).
 * Exits with code 1 if the new build removes an export or changes its type,
 * so a RedX release never silently drops something the bot imports.
 */
import { pathToFileURL } from 'url'
import { resolve } from 'path'

const [oldDir, newDir] = process.argv.slice(2)
if (!oldDir || !newDir) {
	console.error('usage: node scripts/redx-api-diff.mjs <old-package-dir> <new-package-dir>')
	process.exit(2)
}

const load = dir => import(pathToFileURL(resolve(dir, 'lib/index.js')).href)
const [before, after] = await Promise.all([load(oldDir), load(newDir)])

const removed = Object.keys(before).filter(k => !(k in after))
const changed = Object.keys(before).filter(k => k in after && typeof before[k] !== typeof after[k])
const added = Object.keys(after).filter(k => !(k in before))

for (const ns of ['Browsers', 'DisconnectReason']) {
	for (const key of Object.keys(before[ns] || {})) {
		if (!(key in (after[ns] || {}))) removed.push(`${ns}.${key}`)
	}
}

console.log(`exports: ${Object.keys(before).length} -> ${Object.keys(after).length} (+${added.length})`)
if (added.length) console.log('added:', added.sort().join(', '))
if (removed.length) console.log('REMOVED:', removed.join(', '))
if (changed.length) console.log('TYPE CHANGED:', changed.join(', '))
process.exit(removed.length || changed.length ? 1 : 0)
