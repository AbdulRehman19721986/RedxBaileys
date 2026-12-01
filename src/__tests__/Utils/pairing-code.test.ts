import { DEFAULT_PAIRING_CODE } from '../../Defaults'

describe('REDX pairing defaults', () => {
	it('uses the configured 8-character default pairing code', () => {
		expect(DEFAULT_PAIRING_CODE).toBe('Redxmini')
		expect(DEFAULT_PAIRING_CODE).toHaveLength(8)
	})
})
