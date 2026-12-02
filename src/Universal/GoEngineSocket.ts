import { EventEmitter } from 'node:events'
import { readFile, unlink } from 'node:fs/promises'
import { GoEngineClient, type UniversalEngineOptions, type UniversalEngineStatus } from './GoEngineClient'

export type GoEngineSocketConfig = UniversalEngineOptions & {
  connect?: boolean
}

export type GoEngineMessageContent = {
  text?: string
  image?: { path?: string; data?: Buffer | Uint8Array | string; mimetype?: string; caption?: string; fileName?: string }
  video?: { path?: string; data?: Buffer | Uint8Array | string; mimetype?: string; caption?: string; seconds?: number }
  audio?: { path?: string; data?: Buffer | Uint8Array | string; mimetype?: string; ptt?: boolean; seconds?: number }
  document?: { path?: string; data?: Buffer | Uint8Array | string; mimetype?: string; fileName?: string; caption?: string }
  location?: { degreesLatitude: number; degreesLongitude: number; name?: string; address?: string; url?: string; comment?: string; live?: boolean; accuracyInMeters?: number; speedInMps?: number }
  poll?: { name: string; values: string[]; selectableCount?: number }
  contacts?: Array<{ displayName: string; vcard?: string; phone: string; organization?: string; email?: string }>
  buttons?: { title?: string; body: string; footer?: string; buttons: Array<{ buttonId: string; buttonText: { displayText: string } }> }
}

export type GoEngineSentMessage = { key: { remoteJid: string; id: string; fromMe: true } }

/** Synchronous Baileys-shaped facade backed by one whatsmeow transport. */
export type GoEngineSocket = {
  ev: EventEmitter
  engine: GoEngineClient
  ready: Promise<void>
  sendMessage(jid: string, content: GoEngineMessageContent): Promise<GoEngineSentMessage>
  connect(): Promise<unknown>
  keepAlive(): Promise<{ enabled: boolean }>
  groupMetadata(jid: string): Promise<unknown>
  groupFetchAllParticipating(): Promise<unknown>
  groupCreate(name: string, participants: string[]): Promise<unknown>
  groupLeave(jid: string): Promise<unknown>
  groupParticipantsUpdate(jid: string, participants: string[], action: 'add' | 'remove' | 'promote' | 'demote'): Promise<unknown>
  groupUpdateSubject(jid: string, subject: string): Promise<unknown>
  groupUpdateDescription(jid: string, description: string): Promise<unknown>
  sendPresenceUpdate(state: 'available' | 'unavailable'): Promise<unknown>
  presenceSubscribe(jid: string): Promise<unknown>
  sendChatPresence(jid: string, state: 'composing' | 'paused', media?: string): Promise<unknown>
  readMessages(keys: Array<{ id: string }>, chat: string, sender?: string): Promise<unknown>
  downloadMessage(message: Record<string, unknown>): Promise<Buffer>
  downloadMediaMessage(message: { message?: Record<string, unknown> } | Record<string, unknown>): Promise<Buffer>
  requestPairingCode(phone: string, customPairingCode?: string): Promise<string>
  status(): Promise<UniversalEngineStatus>
  end(): Promise<void>
  logout(): Promise<void>
  close(): Promise<void>
}

function mediaPayload(kind: 'image' | 'video' | 'audio' | 'document', value: NonNullable<GoEngineMessageContent[typeof kind]>) {
  const media = value as Record<string, unknown>
  const data = media.data
  if (data !== undefined && typeof data !== 'string' && (data as Uint8Array).byteLength > 1024 * 1024) {
    throw new Error('Media data over 1 MiB must be written to a local file and passed using path; large binary payloads are not sent over JSONL')
  }
  if (typeof data === 'string' && Buffer.byteLength(data) > 1024 * 1024) {
    throw new Error('Base64 media data over 1 MiB must be written to a local file and passed using path')
  }
  const normalizedData = data === undefined ? undefined
    : typeof data === 'string' ? data
      : Buffer.from(data as Uint8Array).toString('base64')
  return {
    kind, path: media.path, data: normalizedData, mimeType: media.mimetype,
    fileName: media.fileName, caption: media.caption, ptt: media.ptt, seconds: media.seconds
  }
}

export function makeGoEngineSocket(config: GoEngineSocketConfig): GoEngineSocket {
  const engine = new GoEngineClient(config)
  const ev = new EventEmitter()

  engine.on('engine.event', frame => {
    if (frame && typeof frame === 'object' && typeof (frame as { event?: unknown }).event === 'string') {
      const event = frame as { event: string; data?: unknown }
      ev.emit(event.event, event.data)
    }
    ev.emit('engine.event', frame)
  })
  for (const event of ['protocol.error', 'engine.error', 'stderr', 'exit']) {
    engine.on(event, data => ev.emit(event, data))
  }

  const ready = (async () => {
    try {
      await engine.open()
      if (config.connect !== false) await engine.connect()
    } catch (error) {
      ev.emit('connection.update', { connection: 'close', lastDisconnect: { error } })
      ev.emit('engine.error', error)
      await engine.close().catch(() => undefined)
      throw error
    }
  })()
  void ready.catch(() => undefined)

  const sendMessage: GoEngineSocket['sendMessage'] = async (jid, content) => {
    await ready
    if (!jid?.trim()) throw new Error('jid is required')
    if (!content || typeof content !== 'object') throw new Error('message content is required')

    let id: string
    if (typeof content.text === 'string') {
      id = await engine.sendText(jid, content.text)
    } else if (content.image || content.video || content.audio || content.document) {
      const kind = content.image ? 'image' : content.video ? 'video' : content.audio ? 'audio' : 'document'
      const value = content[kind]!
      const media = mediaPayload(kind, value as NonNullable<GoEngineMessageContent[typeof kind]>)
      const { kind: mediaKind, ...options } = media
      id = await engine.sendMedia(jid, { ...options, kind: mediaKind })
    } else if (content.location) {
      const l = content.location
      id = await engine.sendLocation(jid, {
        latitude: l.degreesLatitude, longitude: l.degreesLongitude, name: l.name,
        address: l.address, url: l.url, comment: l.comment, live: l.live,
        accuracyMeters: l.accuracyInMeters, speedMetersPerSecond: l.speedInMps
      })
    } else if (content.poll) {
      id = await engine.sendPoll(jid, {
        question: content.poll.name, options: content.poll.values,
        selectableOptions: content.poll.selectableCount ?? 1
      })
    } else if (content.contacts?.length) {
      id = await engine.sendContact(jid, content.contacts.map(c => ({
        displayName: c.displayName, phone: c.phone, organization: c.organization, email: c.email
      })))
    } else if (content.buttons) {
      id = await engine.sendButton(jid, {
        title: content.buttons.title, body: content.buttons.body, footer: content.buttons.footer,
        buttons: content.buttons.buttons.map(b => ({ id: b.buttonId, text: b.buttonText.displayText }))
      })
    } else {
      throw new Error('Unsupported message type by current whatsmeow transport')
    }
    return { key: { remoteJid: jid, id, fromMe: true } }
  }

  const downloadMessage: GoEngineSocket['downloadMessage'] = async message => {
    await ready
    const path = await engine.downloadMessage(message)
    try { return await readFile(path) } finally { await unlink(path).catch(() => undefined) }
  }
  const downloadMediaMessage: GoEngineSocket['downloadMediaMessage'] = async input => {
    const wrapped = input as { message?: Record<string, unknown> }
    return downloadMessage((wrapped.message ?? input) as Record<string, unknown>)
  }

  const close = async () => {
    await engine.close()
    ev.removeAllListeners()
  }
  const end = async () => {
    await ready.catch(() => undefined)
    await engine.disconnect().catch(() => undefined)
    await close()
  }

  return {
    ev, engine, ready, sendMessage,
    connect: async () => { await ready; return engine.connect() },
    keepAlive: async () => { await ready; return engine.keepAlive() },
    groupMetadata: async jid => { await ready; return engine.getGroupInfo(jid) },
    groupFetchAllParticipating: async () => { await ready; return engine.getJoinedGroups() },
    groupCreate: async (name, participants) => { await ready; return engine.createGroup({ name, participants }) },
    groupLeave: async jid => { await ready; return engine.leaveGroup(jid) },
    groupParticipantsUpdate: async (jid, participants, action) => { await ready; return engine.updateGroupParticipants(jid, participants, action) },
    groupUpdateSubject: async (jid, subject) => { await ready; return engine.setGroupName(jid, subject) },
    groupUpdateDescription: async (jid, description) => { await ready; return engine.setGroupTopic(jid, description) },
    sendPresenceUpdate: async state => { await ready; return engine.sendPresence(state) },
    presenceSubscribe: async jid => { await ready; return engine.subscribePresence(jid) },
    sendChatPresence: async (jid, state, media = '') => { await ready; return engine.sendChatPresence(jid, state, media) },
    readMessages: async (keys, chat, sender = '') => { await ready; return engine.markRead(keys.map(key => key.id), chat, sender) },
    downloadMessage, downloadMediaMessage,
    requestPairingCode: async (phone, customPairingCode) => {
      await ready
      return engine.requestPairingCode(phone, customPairingCode)
    },
    status: async () => { await ready; return engine.status() },
    end,
    logout: async () => { throw new Error('whatsmeow logout is not implemented; close the socket without deleting the persistent session') },
    close
  }
}
