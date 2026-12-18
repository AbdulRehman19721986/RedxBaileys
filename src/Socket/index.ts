import { resolve } from 'node:path'
import { DEFAULT_CONNECTION_CONFIG } from '../Defaults'
import type { SocketStatus, UserFacingSocketConfig } from '../Types'
import { makeGoEngineSocket } from '../Universal/GoEngineSocket'
import { makeCommunitiesSocket } from './communities'

const makeNodeSocket = (config: UserFacingSocketConfig) => {
	const newConfig = {
		...DEFAULT_CONNECTION_CONFIG,
		...config
	}

	const sock = makeCommunitiesSocket(newConfig)
	// the socket layers copy each other with `...sock`, which turns getters into the
	// value they had when the socket was created; define the live ones on the final object
	const { creds } = sock.authState
	return Object.defineProperties(sock, {
		user: {
			get: () => creds.me,
			enumerable: true,
			configurable: true
		},
		status: {
			get: sock.getStatus,
			enumerable: true,
			configurable: true
		}
	}) as typeof sock & {
		/** Where the socket is in its life: see `SocketStatus`. */
		readonly status: SocketStatus
	}
}

type NodeSocket = ReturnType<typeof makeNodeSocket>

/**
 * Creates the WhatsApp socket.
 *
 * REDX_ENGINE is deliberately opt-in: Node (Baileys) is the default and the only engine with
 * the full API. `REDX_ENGINE=go` returns the Go sidecar adapter, which implements a subset of
 * the socket API (see `GoEngineSocket`); call `makeGoEngineSocket` directly for its exact type.
 */
const makeWASocket = (config: UserFacingSocketConfig): NodeSocket => {
	const engine = (process.env.REDX_ENGINE || 'node').trim().toLowerCase()
	if (engine !== 'node' && engine !== 'go') {
		throw new Error(`Unsupported REDX_ENGINE "${engine}". Use "node" or "go".`)
	}

	if (engine === 'go') {
		// Never reuse the Baileys auth folder. whatsmeow owns a separate SQLite store.
		const databasePath = resolve(process.env.REDX_GO_DATABASE_PATH || './auth_go.sqlite')
		return makeGoEngineSocket({
			databasePath,
			binaryPath: process.env.REDX_ENGINE_PATH,
			sessionId: process.env.REDX_GO_SESSION_ID || 'default',
			connect: true
		}) as unknown as NodeSocket
	}

	return makeNodeSocket(config)
}

export default makeWASocket
