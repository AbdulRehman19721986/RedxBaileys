import { spawn, type ChildProcessWithoutNullStreams } from 'node:child_process'
import { existsSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { createInterface } from 'node:readline'
import { EventEmitter } from 'node:events'

export type UniversalEngineOptions = {
	binaryPath?: string
	sessionId?: string
	databasePath: string
	requestTimeoutMs?: number
}

export type UniversalEngineStatus = {
	connected: boolean
	loggedIn: boolean
	jid?: string
	lid?: string
}

const ENGINE_PROTOCOL_VERSION = 1

type EngineFrame = {
	protocolVersion?: number
	type?: 'response' | 'event'
	id?: string
	event?: string
	data?: unknown
	result?: unknown
	error?: string
}

type PendingRequest = {
	resolve: (value: unknown) => void
	reject: (error: Error) => void
	timer: NodeJS.Timeout
}

/**
 * Owns a REDX Go-engine sidecar process and speaks its private JSON-lines control protocol.
 * The existing makeWASocket API remains untouched until full Baileys parity is proven.
 */
export class GoEngineClient extends EventEmitter {
	private child?: ChildProcessWithoutNullStreams
	private nextId = 0
	private readonly pending = new Map<string, PendingRequest>()
	private readonly sessionId: string
	private readonly timeoutMs: number
	private started = false
	private closed = false

	constructor(private readonly options: UniversalEngineOptions) {
		super()
		if (!options.databasePath.trim()) {
			throw new Error('databasePath is required')
		}
		this.sessionId = options.sessionId || 'default'
		this.timeoutMs = options.requestTimeoutMs ?? 30_000
	}

	async open(): Promise<void> {
		if (this.closed) throw new Error('REDX Go engine client is closed')
		if (!this.started) this.startProcess()
		await this.request('open', { databasePath: this.options.databasePath })
	}

	connect(): Promise<unknown> {
		return this.request('connect', {})
	}

	keepAlive(): Promise<{ enabled: boolean }> {
		return this.request('keepAlive', {})
	}

	pairPhone(phone: string): Promise<string> {
		return this.request('pairPhone', { phone })
	}

	requestPairingCode(phone: string, customPairingCode?: string): Promise<string> {
		const customCode = (customPairingCode ?? 'REDXMINI').trim().toUpperCase()
		if (!/^[A-Z0-9]{8}$/.test(customCode)) {
			return Promise.reject(new Error('Pairing code must be exactly 8 letters or numbers'))
		}
		return this.request('pairPhone', { phone, customCode })
	}

	sendText(jid: string, text: string): Promise<string> {
		return this.request('sendText', { jid, text })
	}

	sendMedia(jid: string, media: Record<string, unknown>): Promise<string> {
		if (!jid.trim()) return Promise.reject(new Error('jid is required'))
		if (!media || typeof media !== 'object') return Promise.reject(new Error('media options are required'))
		return this.request('sendMedia', { jid, media })
	}

	sendButton(jid: string, button: Record<string, unknown>): Promise<string> {
		if (!jid.trim()) return Promise.reject(new Error('jid is required'))
		return this.request('sendButton', { jid, button })
	}

	sendPoll(jid: string, poll: Record<string, unknown>): Promise<string> {
		if (!jid.trim()) return Promise.reject(new Error('jid is required'))
		return this.request('sendPoll', { jid, poll })
	}

	sendLocation(jid: string, location: Record<string, unknown>): Promise<string> {
		if (!jid.trim()) return Promise.reject(new Error('jid is required'))
		return this.request('sendLocation', { jid, location })
	}

	sendContact(jid: string, contacts: Array<Record<string, unknown>>): Promise<string> {
		if (!jid.trim()) return Promise.reject(new Error('jid is required'))
		if (!Array.isArray(contacts) || contacts.length === 0) {
			return Promise.reject(new Error('at least one contact is required'))
		}
		return this.request('sendContact', { jid, contacts })
	}


	getGroupInfo(jid: string): Promise<unknown> { return this.request('getGroupInfo', { jid }) }
	getJoinedGroups(): Promise<unknown> { return this.request('getJoinedGroups', {}) }
	createGroup(group: Record<string, unknown>): Promise<unknown> { return this.request('createGroup', { group }) }
	leaveGroup(jid: string): Promise<unknown> { return this.request('leaveGroup', { jid }) }
	updateGroupParticipants(jid: string, participants: string[], action: 'add' | 'remove' | 'promote' | 'demote'): Promise<unknown> {
		return this.request('updateGroupParticipants', { jid, participants, action })
	}
	setGroupName(jid: string, value: string): Promise<unknown> { return this.request('setGroupName', { jid, value }) }
	setGroupTopic(jid: string, value: string): Promise<unknown> { return this.request('setGroupTopic', { jid, value }) }
	sendPresence(state: 'available' | 'unavailable'): Promise<unknown> { return this.request('sendPresence', { state }) }
	subscribePresence(jid: string): Promise<unknown> { return this.request('subscribePresence', { jid }) }
	sendChatPresence(jid: string, state: 'composing' | 'paused', media = ''): Promise<unknown> {
		return this.request('sendChatPresence', { jid, state, media })
	}
	markRead(ids: string[], chat: string, sender = '', timestamp = Date.now() / 1000, receiptType = 'read'): Promise<unknown> {
		return this.request('markRead', { ids, chat, sender, timestamp: Math.floor(timestamp), receiptType })
	}
	downloadMessage(message: Record<string, unknown>): Promise<string> {
		return this.request('downloadMessage', { message })
	}

	status(): Promise<UniversalEngineStatus> {
		return this.request('status', {})
	}

	disconnect(): Promise<unknown> {
		return this.request('disconnect', {})
	}

	async close(): Promise<void> {
		if (this.closed) return
		try {
			if (this.started && this.child && !this.child.killed) {
				await this.request('close', {})
			}
		} finally {
			this.closed = true
			this.child?.stdin.end()
			this.child?.kill()
			for (const [id, pending] of this.pending) {
				clearTimeout(pending.timer)
				pending.reject(new Error('REDX Go engine client closed'))
				this.pending.delete(id)
			}
		}
	}

	private startProcess(): void {
		const packageRoot = resolve(dirname(fileURLToPath(import.meta.url)), '../..')
		const universalDir = resolve(packageRoot, 'universal')
		const executable = process.platform === 'win32' ? 'redx-engine.exe' : 'redx-engine'
		const packagedBinary = resolve(universalDir, 'bin', `${process.platform}-${process.arch}`, executable)
		const configuredBinary = this.options.binaryPath || process.env.REDX_ENGINE_PATH

		// Prefer an explicitly configured or package-bundled native executable.
		// When the package is installed from source without a prebuilt binary,
		// compile/run the bundled Go sidecar automatically. This removes the need
		// to configure REDX_ENGINE_PATH on hosts that provide Go + a C toolchain.
		let command: string
		let args: string[]
		let cwd: string | undefined
		if (configuredBinary) {
			command = configuredBinary
			args = []
		} else if (existsSync(packagedBinary)) {
			command = packagedBinary
			args = []
		} else if (existsSync(resolve(universalDir, 'go.mod'))) {
			command = process.env.GO_BINARY || 'go'
			args = ['run', './cmd/redx-engine']
			cwd = universalDir
		} else {
			throw new Error(
				'REDX Hybrid sidecar is missing. Install the package with its universal/ Go source and Go 1.26+ plus a C compiler, or provide REDX_ENGINE_PATH.'
			)
		}

		const child = spawn(command, args, {
			cwd,
			stdio: ['pipe', 'pipe', 'pipe'],
			windowsHide: true,
			env: { ...process.env, GOTOOLCHAIN: process.env.GOTOOLCHAIN || 'auto' }
		})
		this.child = child
		this.started = true

		const stdout = createInterface({ input: child.stdout })
		stdout.on('line', line => this.handleLine(line))
		child.stderr.on('data', chunk => this.emit('stderr', chunk.toString()))
		child.on('error', error => {
			const reason = new Error(
				`Unable to start REDX Hybrid sidecar using "${command}": ${error.message}. ${command === 'go' ? 'Install Go 1.26+ and a C compiler, or set REDX_ENGINE_PATH to a built redx-engine executable.' : ''}`
			)
			this.started = false
			this.failAll(reason)
			this.emit('engine.error', reason)
		})
		child.on('exit', (code, signal) => {
			this.started = false
			const reason = new Error(`REDX Go engine exited (code=${code}, signal=${signal})`)
			this.failAll(reason)
			this.emit('exit', { code, signal })
		})
	}

	private handleLine(line: string): void {
		let frame: EngineFrame
		try {
			frame = JSON.parse(line) as EngineFrame
		} catch (error) {
			this.emit('protocol.error', error)
			return
		}

		if (frame.protocolVersion !== ENGINE_PROTOCOL_VERSION) {
			const error = new Error(`Unsupported REDX engine protocol version: ${frame.protocolVersion ?? 'missing'}`)
			this.failAll(error)
			this.emit('protocol.error', error)
			return
		}

		if (frame.type === 'event' && frame.event) {
			this.emit(frame.event, frame.data)
			this.emit('engine.event', frame)
			return
		}
		if (frame.type !== 'response' || !frame.id) {
			this.emit('protocol.error', new Error('Unrecognized REDX engine frame'))
			return
		}

		const pending = this.pending.get(frame.id)
		if (!pending) return
		clearTimeout(pending.timer)
		this.pending.delete(frame.id)
		if (frame.error) pending.reject(new Error(frame.error))
		else pending.resolve(frame.result)
	}

	private request<T = unknown>(method: string, params: Record<string, unknown>): Promise<T> {
		if (this.closed) return Promise.reject(new Error('REDX Go engine client is closed'))
		if (!this.child || !this.started || this.child.killed) {
			return Promise.reject(new Error('REDX Go engine process is not running; call open() first'))
		}
		const id = String(++this.nextId)
		const payload = JSON.stringify({ protocolVersion: ENGINE_PROTOCOL_VERSION, id, session: this.sessionId, method, params }) + '\n'

		return new Promise<T>((resolve, reject) => {
			const timer = setTimeout(() => {
				this.pending.delete(id)
				reject(new Error(`REDX Go engine request timed out: ${method}`))
			}, this.timeoutMs)
			this.pending.set(id, {
				resolve: value => resolve(value as T),
				reject,
				timer
			})
			this.child!.stdin.write(payload, error => {
				if (!error) return
				const pending = this.pending.get(id)
				if (!pending) return
				clearTimeout(pending.timer)
				this.pending.delete(id)
				pending.reject(error)
			})
		})
	}

	private failAll(error: Error): void {
		for (const [id, pending] of this.pending) {
			clearTimeout(pending.timer)
			pending.reject(error)
			this.pending.delete(id)
		}
	}
}
