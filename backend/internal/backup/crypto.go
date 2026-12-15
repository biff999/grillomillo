package backup

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
)

// ErrNoEncryptionKey is returned when BACKUP_ENCRYPTION_KEY is not set.
var ErrNoEncryptionKey = errors.New("BACKUP_ENCRYPTION_KEY ist nicht gesetzt")

// secretBox encrypts small secrets (the B2 application key) for storage in the DB.
type secretBox struct {
	aead cipher.AEAD
}

func newSecretBox(secret string) (*secretBox, error) {
	if secret == "" {
		return nil, nil
	}
	key := sha256.Sum256([]byte(secret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &secretBox{aead: aead}, nil
}

func (b *secretBox) encrypt(plain string) (string, error) {
	if b == nil {
		return "", ErrNoEncryptionKey
	}
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := b.aead.Seal(nonce, nonce, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

func (b *secretBox) decrypt(encoded string) (string, error) {
	if b == nil {
		return "", ErrNoEncryptionKey
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("gespeicherter Schlüssel ist beschädigt: %w", err)
	}
	ns := b.aead.NonceSize()
	if len(raw) < ns {
		return "", errors.New("gespeicherter Schlüssel ist beschädigt")
	}
	plain, err := b.aead.Open(nil, raw[:ns], raw[ns:], nil)
	if err != nil {
		return "", errors.New("gespeicherter Schlüssel kann nicht entschlüsselt werden (wurde BACKUP_ENCRYPTION_KEY geändert?)")
	}
	return string(plain), nil
}
