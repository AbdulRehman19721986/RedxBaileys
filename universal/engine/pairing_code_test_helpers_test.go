package engine

import (
	"crypto/aes"
	"crypto/cipher"
)

func aesNewCipherForTest(key []byte) (cipher.Block, error) { return aes.NewCipher(key) }
func cipherNewCTRForTest(block cipher.Block, iv, input, output []byte) {
	cipher.NewCTR(block, iv).XORKeyStream(output, input)
}
