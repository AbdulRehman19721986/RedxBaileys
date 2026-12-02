package engine

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
)

const (
	DefaultREDXPairingCode = "REDXMINI"
	pairingCodeIterations  = 2 << 16
	pairingCodeKeyBytes    = 32
	pairingSaltBytes       = 32
	pairingIVBytes         = aes.BlockSize
)

// NormalizePairingCode applies REDX's existing pairing-code rules:
// default to REDXMINI, trim whitespace, uppercase, and require 8 ASCII
// letters or digits. The protocol currently sends the normalized value.
func NormalizePairingCode(code string) (string, error) {
	if strings.TrimSpace(code) == "" {
		code = DefaultREDXPairingCode
	}
	code = strings.ToUpper(strings.TrimSpace(code))
	if len(code) != 8 {
		return "", errors.New("pairing code must be exactly 8 letters or numbers")
	}
	for i := 0; i < len(code); i++ {
		ch := code[i]
		if !((ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9')) {
			return "", errors.New("pairing code must be exactly 8 letters or numbers")
		}
	}
	return code, nil
}

// DerivePairingCodeKey matches REDX's PBKDF2-HMAC-SHA256 derivation:
// 131,072 iterations and a 32-byte output.
func DerivePairingCodeKey(code string, salt []byte) ([]byte, error) {
	normalized, err := NormalizePairingCode(code)
	if err != nil {
		return nil, err
	}
	if len(salt) != pairingSaltBytes {
		return nil, fmt.Errorf("pairing salt must be %d bytes", pairingSaltBytes)
	}
	key, err := pbkdf2.Key(sha256.New, normalized, salt, pairingCodeIterations, pairingCodeKeyBytes)
	if err != nil {
		return nil, fmt.Errorf("derive pairing-code key: %w", err)
	}
	return key, nil
}

// WrapPairingEphemeralPublicKey creates the exact REDX registration payload:
// salt(32) || IV(16) || AES-256-CTR(ephemeral public key).
// The caller supplies cryptographically-random salt and IV so this function
// remains deterministic/testable and never weakens randomness.
func WrapPairingEphemeralPublicKey(code string, salt, iv, ephemeralPublicKey []byte) ([]byte, error) {
	if len(iv) != pairingIVBytes {
		return nil, fmt.Errorf("pairing IV must be %d bytes", pairingIVBytes)
	}
	if len(ephemeralPublicKey) == 0 {
		return nil, errors.New("pairing ephemeral public key is required")
	}
	key, err := DerivePairingCodeKey(code, salt)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("initialize pairing cipher: %w", err)
	}
	ciphertext := make([]byte, len(ephemeralPublicKey))
	cipher.NewCTR(block, iv).XORKeyStream(ciphertext, ephemeralPublicKey)

	payload := make([]byte, 0, len(salt)+len(iv)+len(ciphertext))
	payload = append(payload, salt...)
	payload = append(payload, iv...)
	payload = append(payload, ciphertext...)
	return payload, nil
}
