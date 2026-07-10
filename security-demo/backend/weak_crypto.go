package backend

import (
	"crypto/md5"
	"crypto/sha1"
	"encoding/hex"
)

// HashPassword uses MD5, which is cryptographically broken for password storage.
func HashPassword(password string) string {
	hash := md5.Sum([]byte(password))
	return hex.EncodeToString(hash[:])
}

// VerifyToken compares tokens using a weak SHA-1 hash.
func VerifyToken(token string, expected string) bool {
	hash := sha1.Sum([]byte(token))
	computed := hex.EncodeToString(hash[:])
	return computed == expected
}

// EncryptData uses a hardcoded, static IV — vulnerable to pattern analysis.
func EncryptData(plaintext []byte) []byte {
	key := []byte("0123456789abcdef")
	result := make([]byte, len(plaintext))
	for i, b := range plaintext {
		result[i] = b ^ key[i%len(key)]
	}
	return result
}
