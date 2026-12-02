import { EventEmitter } from 'node:events'
import { GoEngineClient, type UniversalEngineOptions, type UniversalEngineStatus } from './GoEngineClient'

export type GoEngineSocketConfig = UniversalEngineOptions & {
  /** Connect immediately after opening the Go sidecar. Defaults to true. */
  connect?: boolean
}

export type GoEngineMessageContent = {
  text?: string
  image?: { url?: string; path?: string; data?: Buffer | Uint8Array | string; mimetype?: string; caption?: string; fileName?: string }
  video?: { url?: string; path?: string; data?: Buffer | Uint8Array | string; mimetype?: string; caption?: string; seconds?: number }
  audio?: { url?: string; path?: string; data?: Buffer | Uint8Array | string; mimetype?: string; ptt?: boolean; seconds?: number }
  document?: { url?: string; path?: string; data?: Buffer | Uint8Array | string; mimetype?: string; fileName?: string; caption?: string }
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
  status(): Promise<UniversalEngineStatus>
  end(): Promise<void>
  logout(): Promise<void>
  close(): Promise<void>
}

function mediaPayload(kind: 'image' | 'video' | 'audio' | 'document', value: NonNullable<GoEngineMessageContent[typeof kind]>) {
  const media = value as Record<string, unknown>
  const data = media.data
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
    status: () => engine.status(),
    end,
    // whatsmeow session logout is intentionally not conflated with process close.
    logout: async () => { throw new Error('Go engine logout is not implemented; close the socket without deleting the persistent session') },
    close
  }
}
