import { EventEmitter } from 'node:events'
import { GoEngineClient, type UniversalEngineOptions, type UniversalEngineStatus } from './GoEngineClient'

export type GoEngineSocketConfig = UniversalEngineOptions & {
  /** Connect immediately after opening the Go sidecar. Defaults to true. */
  connect?: boolean
}

export type GoEngineSocket = {
  ev: EventEmitter
  engine: GoEngineClient
  sendMessage(jid: string, content: { text: string }): Promise<{ key: { remoteJid: string; id: string; fromMe: true } }>
  connect(): Promise<unknown>
  status(): Promise<UniversalEngineStatus>
  end(): Promise<void>
  logout(): Promise<void>
  close(): Promise<void>
}

/**
 * Explicit opt-in socket facade for the current Go engine.
 *
 * This is deliberately NOT exported as makeWASocket: the Go transport does
 * not yet implement Baileys auth-state, message/event, group or media parity.
 * The regular makeWASocket implementation remains the default and unchanged.
 */
export async function makeGoEngineSocket(config: GoEngineSocketConfig): Promise<GoEngineSocket> {
  const engine = new GoEngineClient(config)
  const ev = new EventEmitter()
  const forward = (event: string) => engine.on(event, data => ev.emit(event, data))

  for (const event of [
    'connection.update',
    'creds.update',
    'messages.upsert',
    'messages.update',
    'groups.upsert',
    'contacts.upsert',
    'protocol.error',
    'stderr',
    'exit'
  ]) forward(event)

  engine.on('engine.event', frame => ev.emit('engine.event', frame))

  try {
    await engine.open()
    if (config.connect !== false) await engine.connect()
  } catch (error) {
    await engine.close().catch(() => undefined)
    throw error
  }

  const sendMessage: GoEngineSocket['sendMessage'] = async (jid, content) => {
    if (!jid?.trim()) throw new Error('jid is required')
    if (!content || typeof content.text !== 'string') {
      throw new Error('Current Go socket facade supports text messages only; media and rich-message Baileys parity is not implemented')
    }
    const id = await engine.sendText(jid, content.text)
    return { key: { remoteJid: jid, id, fromMe: true } }
  }

  const close = async () => {
    await engine.close()
    ev.removeAllListeners()
  }

  return {
    ev,
    engine,
    sendMessage,
    connect: () => engine.connect(),
    status: () => engine.status(),
    end: close,
    logout: close,
    close
  }
}
