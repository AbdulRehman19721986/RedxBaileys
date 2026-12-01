import { jest } from '@jest/globals'
import { randomBytes } from 'crypto'
import { downloadContentFromMessage } from '../../Utils/messages-media'

const DIRECT_PATH = '/v/t62.15575-24/123_456_n.enc?ccb=11-4&oh=abc&oe=def&_nc_sid=5e03e0'

const captureDownloadUrl = async (message: { url?: string; directPath?: string }) => {
	const fetchSpy = jest.spyOn(globalThis, 'fetch').mockRejectedValue(new Error('stop'))
	try {
		await expect(
			downloadContentFromMessage({ mediaKey: randomBytes(32), ...message }, 'sticker')
		).rejects.toThrow('stop')
		return String(fetchSpy.mock.calls[0]?.[0])
	} finally {
		fetchSpy.mockRestore()
	}
}

describe('downloadContentFromMessage media host', () => {
	it('uses the default CDN when the URL contains the a.whatsapp.net placeholder host', async () => {
		const url = await captureDownloadUrl({
			url: `https://a.whatsapp.net${DIRECT_PATH}&mms3=true`,
			directPath: DIRECT_PATH
		})
		expect(url).toBe(`https://mmg.whatsapp.net${DIRECT_PATH}`)
	})

	it('preserves a real CDN host from the media URL', async () => {
		const url = await captureDownloadUrl({
			url: `https://media-cdn-1.cdn.whatsapp.net${DIRECT_PATH}&mms3=true`,
			directPath: DIRECT_PATH
		})
		expect(url).toBe(`https://media-cdn-1.cdn.whatsapp.net${DIRECT_PATH}`)
	})

	it('uses the default CDN when only directPath is present', async () => {
		const url = await captureDownloadUrl({ directPath: DIRECT_PATH })
		expect(url).toBe(`https://mmg.whatsapp.net${DIRECT_PATH}`)
	})
})
