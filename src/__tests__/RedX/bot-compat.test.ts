/**
 * Compatibility contract for RedX Mini Bot (redxminibot_beckend).
 *
 * The bot consumes this package through the `@whiskeysockets/baileys` alias and
 * relies on the exports and socket members listed here. If one of these
 * assertions fails, the change breaks the bot: add a compatibility shim instead
 * of editing this list.
 */
import P from 'pino'
import { DEFAULT_CONNECTION_CONFIG, DEFAULT_PAIRING_CODE } from '../../Defaults'
import * as Baileys from '../../index'

const BOT_FUNCTION_EXPORTS = [
	'makeWASocket',
	'useMultiFileAuthState',
	'fetchLatestBaileysVersion',
	'fetchLatestWaWebVersion',
	'makeCacheableSignalKeyStore',
	'makeInMemoryStore',
	'jidNormalizedUser',
	'jidDecode',
	'jidEncode',
	'areJidsSameUser',
	'isJidGroup',
	'isJidBroadcast',
	'isJidNewsletter',
	'isLidUser',
	'generateWAMessage',
	'generateWAMessageContent',
	'generateWAMessageFromContent',
	'generateForwardMessageContent',
	'prepareWAMessageMedia',
	'downloadContentFromMessage',
	'downloadMediaMessage',
	'normalizeMessageContent',
	'getContentType',
	'extractMessageContent',
	'delay',
	'checkStatusWA',
	'initAuthCreds',
	'BufferJSON'
] as const

describe('RedX Mini Bot compatibility contract', () => {
	it.each(BOT_FUNCTION_EXPORTS)('exports %s', name => {
		expect((Baileys as Record<string, unknown>)[name]).toBeDefined()
	})

	it('default export is makeWASocket', () => {
		expect(Baileys.default).toBe(Baileys.makeWASocket)
	})

	it('exposes proto with WebMessageInfo and Message', () => {
		expect(typeof Baileys.proto.WebMessageInfo.fromObject).toBe('function')
		expect(typeof Baileys.proto.Message.encode).toBe('function')
	})

	it('keeps DisconnectReason codes the bot switches on', () => {
		expect(Baileys.DisconnectReason.loggedOut).toBe(401)
		expect(Baileys.DisconnectReason.connectionReplaced).toBe(440)
		expect(Baileys.DisconnectReason.restartRequired).toBe(515)
		expect(Baileys.DisconnectReason.badSession).toBe(500)
		expect(Baileys.DisconnectReason.timedOut).toBe(408)
	})

	it('keeps Browsers presets used by the bot', () => {
		expect(Baileys.Browsers.androidPhone('Chrome')).toHaveLength(3)
		expect(Baileys.Browsers.ubuntu('Chrome')).toHaveLength(3)
		expect(Baileys.Browsers.macOS('Desktop')).toHaveLength(3)
	})

	it('keeps REDX branding defaults', () => {
		expect(DEFAULT_PAIRING_CODE).toBe('REDXMINI')
		expect(DEFAULT_CONNECTION_CONFIG.syncFullHistory).toBe(false)
	})
})

const BOT_SOCKET_MEMBERS = [
	'ev',
	'ws',
	'authState',
	'end',
	'logout',
	'requestPairingCode',
	'sendMessage',
	'relayMessage',
	'readMessages',
	'sendReceipt',
	'sendPresenceUpdate',
	'presenceSubscribe',
	'groupMetadata',
	'groupFetchAllParticipating',
	'groupParticipantsUpdate',
	'groupInviteCode',
	'groupAcceptInvite',
	'profilePictureUrl',
	'updateProfileStatus',
	'onWhatsApp',
	'fetchStatus',
	'updateBlockStatus',
	'chatModify',
	'newsletterMetadata',
	'newsletterFollow',
	'newsletterReactMessage',
	'newsletterJidFromInvite',
	'newsletterVotePoll',
	'readStatus',
	'reactToStatus',
	'sendStatus',
	'getLIDForPN',
	'getPNForLID',
	'signalRepository',
	'waUploadToServer'
] as const

describe('RedX Mini Bot socket contract', () => {
	const { state } = { state: { creds: Baileys.initAuthCreds(), keys: { get: async () => ({}), set: async () => {} } } }
	const sock = Baileys.makeWASocket({
		auth: state as never,
		autoConnect: false,
		logger: P({ level: 'silent' })
	})

	afterAll(async () => {
		await sock.destroy?.()
	})

	it('exposes a live user property (undefined until login)', () => {
		expect('user' in sock).toBe(true)
	})

	it.each(BOT_SOCKET_MEMBERS)('socket exposes %s', name => {
		expect((sock as unknown as Record<string, unknown>)[name]).toBeDefined()
	})
})
