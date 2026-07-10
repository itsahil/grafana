package httpclient

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Parallel()

	client := New()
	require.NotNil(t, client)
	require.NotNil(t, client.Transport)
}

func TestNewHTTPTransport(t *testing.T) {
	t.Parallel()

	transport, ok := NewHTTPTransport().(*http.Transport)
	require.True(t, ok)

	assert.Equal(t, 100, transport.MaxIdleConns)
	assert.Equal(t, 90*time.Second, transport.IdleConnTimeout)
	assert.Equal(t, 10*time.Second, transport.TLSHandshakeTimeout)
	assert.Equal(t, 1*time.Second, transport.ExpectContinueTimeout)
	assert.True(t, transport.ForceAttemptHTTP2)
	require.NotNil(t, transport.DialContext)
}
