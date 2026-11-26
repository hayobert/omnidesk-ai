// Package security 提供与业务无关的密钥解析与 AES-256-GCM 加解密能力。
// 业务模块通过传入各自的 AAD 区分密文用途，避免凭据在不同上下文间混用。
package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"strings"
)

var (
	// ErrEncryptionKeyInvalid 表示密钥不是 32 字节的 AES-256 密钥。
	ErrEncryptionKeyInvalid = errors.New("AES-256 encryption key must be 32 bytes")
	// ErrCiphertextMalformed 表示密文长度不足以容纳 nonce 与认证标签。
	ErrCiphertextMalformed = errors.New("encrypted payload is malformed")
)

// parseKeyBytes 统一解析 32 字节密钥的 raw / hex / base64 三种格式；
// 各业务模块保留自己的错误文案。
func parseKeyBytes(raw string) ([]byte, bool) {
	raw = strings.TrimSpace(raw)
	if decoded, err := base64.StdEncoding.DecodeString(raw); err == nil && len(decoded) == 32 {
		return decoded, true
	}
	if decoded, err := base64.RawStdEncoding.DecodeString(raw); err == nil && len(decoded) == 32 {
		return decoded, true
	}
	if decoded, err := hex.DecodeString(raw); err == nil && len(decoded) == 32 {
		return decoded, true
	}
	if len(raw) == 32 {
		return []byte(raw), true
	}
	return nil, false
}

// ParseAES256Key 接受 32 字节 raw、64 位 hex 或（标准/Raw）base64 编码的 32 字节。
func ParseAES256Key(raw string) ([]byte, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, errors.New("encryption key is not configured")
	}
	if key, ok := parseKeyBytes(raw); ok {
		return key, nil
	}
	return nil, errors.New("encryption key must be 32 raw bytes, 64 hex characters or base64-encoded 32 bytes")
}

// NewGCM 用 32 字节密钥构造 AES-256-GCM，供需要自定义错误文案的模块复用。
func NewGCM(key []byte) (cipher.AEAD, error) {
	if len(key) != 32 {
		return nil, ErrEncryptionKeyInvalid
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// EncryptGCMBytes 使用 AES-256-GCM 加密，返回 nonce||ciphertext。
func EncryptGCMBytes(key, plaintext, aad []byte) ([]byte, error) {
	gcm, err := NewGCM(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return append(nonce, gcm.Seal(nil, nonce, plaintext, aad)...), nil
}

// EncryptGCM 是 EncryptGCMBytes 的字符串入口。
func EncryptGCM(key []byte, plaintext string, aad []byte) ([]byte, error) {
	return EncryptGCMBytes(key, []byte(plaintext), aad)
}

// DecryptGCMBytes 解密 nonce||ciphertext 格式的密文。
func DecryptGCMBytes(key, ciphertext, aad []byte) ([]byte, error) {
	gcm, err := NewGCM(key)
	if err != nil {
		return nil, err
	}
	if len(ciphertext) < gcm.NonceSize()+gcm.Overhead() {
		return nil, ErrCiphertextMalformed
	}
	return gcm.Open(nil, ciphertext[:gcm.NonceSize()], ciphertext[gcm.NonceSize():], aad)
}

// DecryptGCM 是 DecryptGCMBytes 的字符串入口，保持历史错误文案。
func DecryptGCM(key, ciphertext, aad []byte) (string, error) {
	plain, err := DecryptGCMBytes(key, ciphertext, aad)
	if err != nil {
		if errors.Is(err, ErrEncryptionKeyInvalid) || errors.Is(err, ErrCiphertextMalformed) {
			return "", err
		}
		return "", errors.New("could not decrypt payload")
	}
	return string(plain), nil
}
