package httpclient

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	client := New()
	require.NotNil(t, client)
	require.NotNil(t, client.Transport)

	transport, ok := client.Transport.(*http.Transport)
	require.True(t, ok, "Transport should be *http.Transport")
	assert.True(t, transport.ForceAttemptHTTP2)
	assert.Equal(t, 100, transport.MaxIdleConns)
	assert.Equal(t, 90*time.Second, transport.IdleConnTimeout)
	assert.Equal(t, 10*time.Second, transport.TLSHandshakeTimeout)
	assert.Equal(t, 1*time.Second, transport.ExpectContinueTimeout)
	assert.NotNil(t, transport.Proxy)
	assert.NotNil(t, transport.DialContext)
}

func TestNewHTTPTransport(t *testing.T) {
	rt := NewHTTPTransport()
	require.NotNil(t, rt)

	transport, ok := rt.(*http.Transport)
	require.True(t, ok, "should return *http.Transport")

	// Each call should return a distinct transport instance so mutations
	// to http.DefaultTransport (or a previously returned transport) do not leak.
	other := NewHTTPTransport().(*http.Transport)
	assert.NotSame(t, transport, other)

	assert.True(t, transport.ForceAttemptHTTP2)
	assert.Equal(t, 100, transport.MaxIdleConns)
	assert.Equal(t, 90*time.Second, transport.IdleConnTimeout)
	assert.Equal(t, 10*time.Second, transport.TLSHandshakeTimeout)
	assert.Equal(t, 1*time.Second, transport.ExpectContinueTimeout)
}
