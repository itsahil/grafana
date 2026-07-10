package util

import (
	"crypto/tls"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTlsNameToVersion(t *testing.T) {
	tests := []struct {
		tlsVer   string
		expected uint16
	}{
		{"TLS1.0", tls.VersionTLS10},
		{"TLS1.1", tls.VersionTLS11},
		{"TLS1.2", tls.VersionTLS12},
		{"TLS1.3", tls.VersionTLS13},
		{"SSSL", 0},
	}

	for _, testcase := range tests {
		verStr, _ := TlsNameToVersion(testcase.tlsVer)
		assert.EqualValues(t, testcase.expected, verStr)
	}
}

func TestTlsCiphersToIDs(t *testing.T) {
	t.Run("empty or nil returns nil without error", func(t *testing.T) {
		ids, err := TlsCiphersToIDs(nil)
		assert.NoError(t, err)
		assert.Nil(t, ids)

		ids, err = TlsCiphersToIDs([]string{})
		assert.NoError(t, err)
		assert.Nil(t, ids)
	})

	t.Run("known cipher names resolve to IDs", func(t *testing.T) {
		ids, err := TlsCiphersToIDs([]string{
			"TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256",
			"tls_aes_128_gcm_sha256",
		})
		assert.NoError(t, err)
		assert.Equal(t, []uint16{
			tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
			tls.TLS_AES_128_GCM_SHA256,
		}, ids)
	})

	t.Run("unknown cipher returns error with resolved IDs", func(t *testing.T) {
		ids, err := TlsCiphersToIDs([]string{
			"TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256",
			"TLS_NOT_A_REAL_CIPHER",
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "TLS_NOT_A_REAL_CIPHER")
		assert.Equal(t, []uint16{tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256}, ids)
	})
}

func TestTlsCipherIdsToString(t *testing.T) {
	t.Run("empty IDs returns empty string", func(t *testing.T) {
		assert.Equal(t, "", TlsCipherIdsToString(nil))
		assert.Equal(t, "", TlsCipherIdsToString([]uint16{}))
	})

	t.Run("formats known cipher IDs as comma-separated names", func(t *testing.T) {
		result := TlsCipherIdsToString([]uint16{
			tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
			tls.TLS_AES_128_GCM_SHA256,
		})
		assert.Equal(t, "TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,TLS_AES_128_GCM_SHA256", result)
	})
}
