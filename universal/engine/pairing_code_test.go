package engine

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestNormalizePairingCodeMatchesREDXRules(t *testing.T) {
	tests := []struct{ input, want string }{
		{"", "REDXMINI"},
		{"  redxmini  ", "REDXMINI"},
		{"a1b2c3d4", "A1B2C3D4"},
	}
	for _, tt := range tests {
		got, err := NormalizePairingCode(tt.input)
		if err != nil || got != tt.want {
			t.Fatalf("NormalizePairingCode(%q) = %q, %v; want %q", tt.input, got, err, tt.want)
		}
	}
	for _, invalid := range []string{"short", "123456789", "ABCD-123", "ÄBCDEFGH"} {
		if _, err := NormalizePairingCode(invalid); err == nil {
			t.Errorf("NormalizePairingCode(%q) unexpectedly succeeded", invalid)
		}
	}
}

func TestDerivePairingCodeKeyMatchesREDXPBKDF2Parameters(t *testing.T) {
	salt := make([]byte, pairingSaltBytes)
	for i := range salt {
		salt[i] = byte(i)
	}
	got, err := DerivePairingCodeKey("redxmini", salt)
	if err != nil {
		t.Fatal(err)
	}
	const want = "821e0d5838b1446d57b21a0f001b40da94ff62833152a1df6f0178c4de1491df"
	if hex.EncodeToString(got) != want {
		t.Fatalf("derived key = %x, want %s", got, want)
	}
}

func TestWrapPairingEphemeralPublicKeyPayload(t *testing.T) {
	salt := make([]byte, pairingSaltBytes)
	iv := make([]byte, pairingIVBytes)
	for i := range salt { salt[i] = byte(i) }
	for i := range iv { iv[i] = byte(i + 32) }
	publicKey := []byte("redx-ephemeral-public-key")
	payload, err := WrapPairingEphemeralPublicKey("Redxmini", salt, iv, publicKey)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(payload[:len(salt)], salt) || !bytes.Equal(payload[len(salt):len(salt)+len(iv)], iv) {
		t.Fatal("pairing payload must prefix salt then IV")
	}
	key, err := DerivePairingCodeKey("REDXMINI", salt)
	if err != nil { t.Fatal(err) }
	// CTR uses the same operation for encryption and decryption.
	block, err := aesNewCipherForTest(key)
	if err != nil { t.Fatal(err) }
	decoded := make([]byte, len(publicKey))
	cipherNewCTRForTest(block, iv, payload[len(salt)+len(iv):], decoded)
	if !bytes.Equal(decoded, publicKey) {
		t.Fatalf("wrapped ephemeral key did not round-trip: %q", decoded)
	}
}

func TestDerivePairingCodeKeyRejectsWrongSaltSize(t *testing.T) {
	if _, err := DerivePairingCodeKey("REDXMINI", []byte("short")); err == nil {
		t.Fatal("expected invalid salt length error")
	}
}
