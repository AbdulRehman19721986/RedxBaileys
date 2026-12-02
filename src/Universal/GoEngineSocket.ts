import { EventEmitter } from 'node:events'
import { readFile, unlink } from 'node:fs/promises'
import { GoEngineClient, type UniversalEngineOptions, type UniversalEngineStatus } from './GoEngineClient'

export type GoEngineSocketConfig = UniversalEngineOptions & {
  /** Connect immediately after opening the Go sidecar. Defaults to true. */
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

export type GoEngineSocket = {
  ev: EventEmitter
  engine: GoEngineClient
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
    kind,
    path: media.path,
    data: normalizedData,
    mimeType: media.mimetype,
    fileName: media.fileName,
    caption: media.caption,
    ptt: media.ptt,
    seconds: media.seconds
  }
}

/** Explicit Go transport facade. It does not replace the full Baileys socket yet. */
export async function makeGoEngineSocket(config: GoEngineSocketConfig): Promise<GoEngineSocket> {
  const engine = new GoEngineClient(config)
  const ev = new EventEmitter()

  // Forward every engine event, including events added by newer Go releases.
  engine.on('engine.event', frame => {
    if (frame && typeof frame === 'object' && typeof (frame as { event?: unknown }).event === 'string') {
      const event = frame as { event: string; data?: unknown }
      ev.emit(event.event, event.data)
    }
    ev.emit('engine.event', frame)
  })
  for (const event of ['protocol.error', 'stderr', 'exit']) {
    engine.on(event, data => ev.emit(event, data))
  }

  try {
    await engine.open()
    if (config.connect !== false) await engine.connect()
  } catch (error) {
    await engine.close().catch(() => undefined)
    throw error
  }

  const sendMessage: GoEngineSocket['sendMessage'] = async (jid, content) => {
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
      throw new Error('Unsupported message type by current Go engine facade')
    }

    return { key: { remoteJid: jid, id, fromMe: true } }
  }

  const close = async () => {
    await engine.close()
    ev.removeAllListeners()
  }
  const end = async () => {
    await engine.disconnect().catch(() => undefined)
    await close()
  }

  return {
    ev, engine, sendMessage,
    connect: () => engine.connect(),
    keepAlive: () => engine.keepAlive(),
    groupMetadata: jid => engine.getGroupInfo(jid),
    groupFetchAllParticipating: () => engine.getJoinedGroups(),
    groupCreate: (name, participants) => engine.createGroup({ name, participants }),
    groupLeave: jid => engine.leaveGroup(jid),
    groupParticipantsUpdate: (jid, participants, action) => engine.updateGroupParticipants(jid, participants, action),
    groupUpdateSubject: (jid, subject) => engine.setGroupName(jid, subject),
    groupUpdateDescription: (jid, description) => engine.setGroupTopic(jid, description),
    sendPresenceUpdate: state => engine.sendPresence(state),
    presenceSubscribe: jid => engine.subscribePresence(jid),
    sendChatPresence: (jid, state, media = '') => engine.sendChatPresence(jid, state, media),
    readMessages: (keys, chat, sender = '') => engine.markRead(keys.map(key => key.id), chat, sender),
    downloadMessage: async message => {
      const path = await engine.downloadMessage(message)
      try { return await readFile(path) } finally { await unlink(path).catch(() => undefined) }
    },
    downloadMediaMessage: async input => {
      const message = (input as { message?: Record<string, unknown> }).message ?? input
      return (await (async () => {
        const path = await engine.downloadMessage(message as Record<string, unknown>)
        try { return await readFile(path) } finally { await unlink(path).catch(() => undefined) }
      })())
    },
    requestPairingCode: async (phone, customPairingCode) => engine.requestPairingCode(phone, customPairingCode),
    status: () => engine.status(),
    end,
    // whatsmeow session logout is intentionally not conflated with process close.
    logout: async () => { throw new Error('Go engine logout is not implemented; close the socket without deleting the persistent session') },
    close
  }
}
