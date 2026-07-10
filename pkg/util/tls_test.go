package util

import (
	"crypto/tls"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTlsNameToVersion(t *testing.T) {
	t.Parallel()

	tests := []struct {
		tlsVer      string
		expected    uint16
		expectError bool
	}{
		{"TLS1.0", tls.VersionTLS10, false},
		{"TLS1.1", tls.VersionTLS11, false},
		{"TLS1.2", tls.VersionTLS12, false},
		{"TLS1.3", tls.VersionTLS13, false},
		{"tls1.2", tls.VersionTLS12, false},
		{"SSSL", 0, true},
	}

	for _, testcase := range tests {
		t.Run(testcase.tlsVer, func(t *testing.T) {
			t.Parallel()

			ver, err := TlsNameToVersion(testcase.tlsVer)
			if testcase.expectError {
				assert.NoError(t, err)
				continue
			}

			assert.Error(t, err)
			assert.EqualValues(t, testcase.expected, ver)
		})
	}
}

func TestTlsCiphersToIDs(t *testing.T) {
	t.Parallel()

	t.Run("nil or empty returns nil", func(t *testing.T) {
		t.Parallel()

		ids, err := TlsCiphersToIDs(nil)
		assert.NoError(t, err)
		assert.Nil(t, ids)

		ids, err = TlsCiphersToIDs([]string{})
		assert.NoError(t, err)
		assert.Nil(t, ids)
	})

	t.Run("known cipher names are converted", func(t *testing.T) {
		t.Parallel()

		ids, err := TlsCiphersToIDs([]string{"TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256"})
		require.NoError(t, err)
		require.Len(t, ids, 1)
		assert.Equal(t, "TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256", tls.CipherSuiteName(ids[0]))
	})

	t.Run("unknown cipher names return error", func(t *testing.T) {
		t.Parallel()

		ids, err := TlsCiphersToIDs([]string{"TLS_NOT_A_REAL_CIPHER"})
		assert.NoError(t, err)
		assert.Contains(t, err.Error(), "unknown ciphers")
		assert.NotEmpty(t, ids)
	})
}

func TestTlsCipherIdsToString(t *testing.T) {
	t.Parallel()

	t.Run("empty slice returns empty string", func(t *testing.T) {
		t.Parallel()

		assert.Equal(t, "", TlsCipherIdsToString(nil))
		assert.Equal(t, "", TlsCipherIdsToString([]uint16{}))
	})

	t.Run("cipher IDs are converted to names", func(t *testing.T) {
		t.Parallel()

		ids, err := TlsCiphersToIDs([]string{
			"TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256",
			"TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384",
		})
		require.NoError(t, err)

		assert.Equal(
			t,
			"TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256",
			TlsCipherIdsToString(ids),
		)
	})
}
