import { resolve } from 'node:path'
import { DEFAULT_CONNECTION_CONFIG } from '../Defaults'
import type { UserFacingSocketConfig } from '../Types'
import { makeCommunitiesSocket } from './communities'
import { makeGoEngineSocket } from '../Universal/GoEngineSocket'

// REDX_ENGINE is deliberately opt-in. Node remains the safe default.
const makeWASocket = (config: UserFacingSocketConfig) => {
  const engine = (process.env.REDX_ENGINE || 'node').trim().toLowerCase()
  if (engine !== 'node' && engine !== 'go') {
    throw new Error(`Unsupported REDX_ENGINE "${engine}". Use "node" or "go".`)
  }

  if (engine === 'go') {
    // Never reuse the Baileys auth folder. whatsmeow owns a separate SQLite store.
    const databasePath = resolve(
      process.env.REDX_GO_DATABASE_PATH || './auth_go.sqlite'
    )
    const goConfig = {
      databasePath,
      binaryPath: process.env.REDX_ENGINE_PATH,
      sessionId: process.env.REDX_GO_SESSION_ID || 'default',
      connect: true
    }
    return makeGoEngineSocket(goConfig)
  }

  const newConfig = {
    ...DEFAULT_CONNECTION_CONFIG,
    ...config
  }
  return makeCommunitiesSocket(newConfig)
}

export default makeWASSocket
