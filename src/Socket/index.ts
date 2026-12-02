import { resolve } from 'node:path'
import { DEFAULT_CONNECTION_CONFIG } from '../Defaults'
import type { UserFacingSocketConfig } from '../Types'
import { makeCommunitiesSocket } from './communities'
import { makeGoEngineSocket } from '../Universal/GoEngineSocket'

/**
 * REDX Hybrid is the default transport. Node Baileys is retained only as an
 * explicit compatibility fallback via REDX_ENGINE=node.
 *
 * Hybrid owns one whatsmeow client and a separate SQLite auth store; the
 * caller's Baileys auth_info object is intentionally never passed to Go.
 */
const makeWASocket = (config: UserFacingSocketConfig) => {
  const engine = (process.env.REDX_ENGINE || 'hybrid').trim().toLowerCase()

  if (engine === 'node') {
    const newConfig = {
      ...DEFAULT_CONNECTION_CONFIG,
      ...config
    }
    return makeCommunitiesSocket(newConfig)
  }

  // Any unset/non-node selection resolves to the one Hybrid core. Never start
  // a second Baileys connection alongside whatsmeow.
  const databasePath = resolve(process.env.REDX_GO_DATABASE_PATH || './auth_go.sqlite')
  return makeGoEngineSocket({
    databasePath,
    binaryPath: process.env.REDX_ENGINE_PATH,
    sessionId: process.env.REDX_GO_SESSION_ID || 'default',
    connect: true
  })
}

export default makeWASocket
