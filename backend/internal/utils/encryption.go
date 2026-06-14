package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"os"
)

// getSecretKey ensures we have a valid 32-byte key for AES-256
func getSecretKey() ([]byte, error) {
	keyStr := os.Getenv("ENCRYPTION_KEY")
	if len(keyStr) == 0 {
		return nil, errors.New("ENCRYPTION_KEY is not set")
	}

	// For AES-256, key must be exactly 32 bytes.
	// If it's shorter, pad it; if it's longer, truncate it.
	key := []byte(keyStr)
	if len(key) < 32 {
		padded := make([]byte, 32)
		copy(padded, key)
		key = padded
	} else if len(key) > 32 {
		key = key[:32]
	}
	return key, nil
}

// Encrypt encrypts plain text string into base64 encoded cipher text
func Encrypt(plainText string) (string, error) {
	key, err := getSecretKey()
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, aesGCM.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	cipherText := aesGCM.Seal(nonce, nonce, []byte(plainText), nil)
	return base64.StdEncoding.EncodeToString(cipherText), nil
}

// Decrypt decrypts base64 encoded cipher text back to plain text
func Decrypt(cipherText string) (string, error) {
	key, err := getSecretKey()
	if err != nil {
		return "", err
	}

	cipherBytes, err := base64.StdEncoding.DecodeString(cipherText)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := aesGCM.NonceSize()
	if len(cipherBytes) < nonceSize {
		return "", errors.New("cipherText too short")
	}

	nonce, cipherTextBytes := cipherBytes[:nonceSize], cipherBytes[nonceSize:]
	plainText, err := aesGCM.Open(nil, nonce, cipherTextBytes, nil)
	if err != nil {
		return "", err
	}

	return string(plainText), nil
}
