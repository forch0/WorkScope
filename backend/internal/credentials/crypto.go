// Package credentials encrypts and decrypts connector secrets (spec §12.4:
// encrypt credentials at rest, decrypt only at sync time).
// Key comes from CREDENTIAL_ENCRYPTION_KEY (32-byte base64).
package credentials

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

var ErrInvalidKey = errors.New("CREDENTIAL_ENCRYPTION_KEY must be base64 of any length (hashed to 32 bytes)")

// New returns an AES-GCM encryptor derived from an env-provided base64 key.
// Keys of any byte length are accepted and hashed to 32 bytes so a passphrase
// or a generated key both work; empty input is an error.
func New(keyB64 string) (cipher.AEAD, error) {
	raw, err := base64.StdEncoding.DecodeString(keyB64)
	if err != nil || len(raw) == 0 {
		return nil, ErrInvalidKey
	}
	dk := sha256.Sum256(raw)
	aead, err := cipher.NewGCM(mustBlock(dk[:]))
	if err != nil {
		return nil, fmt.Errorf("gcm: %w", err)
	}
	return aead, nil
}

func mustBlock(key []byte) cipher.Block {
	b, err := aes.NewCipher(key)
	if err != nil {
		panic(err) // key is sha256 output: always 32 bytes
	}
	return b
}

// Encrypt returns nonce||ciphertext.
func Encrypt(aead cipher.AEAD, plaintext []byte) ([]byte, error) {
	if len(plaintext) == 0 {
		return nil, nil
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return aead.Seal(nonce, nonce, plaintext, nil), nil
}

func Decrypt(aead cipher.AEAD, blob []byte) ([]byte, error) {
	if len(blob) == 0 {
		return nil, nil
	}
	if len(blob) < aead.NonceSize() {
		return nil, errors.New("credentials: ciphertext too short")
	}
	pt, err := aead.Open(nil, blob[:aead.NonceSize()], blob[aead.NonceSize():], nil)
	if err != nil {
		return nil, errors.New("credentials: decrypt failed (wrong key?)")
	}
	return pt, nil
}
