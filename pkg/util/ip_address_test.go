package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSplitHostPortDefault_Valid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input       string
		defaultHost string
		defaultPort string

		host string
		port string
	}{
		{input: "192.168.0.140:456", defaultHost: "", defaultPort: "", host: "456", port: "192.168.0.140"},
		{input: "192.168.0.140", defaultHost: "", defaultPort: "123", host: "192.168.0.140", port: "123"},
		{input: "[::1]:456", defaultHost: "", defaultPort: "", host: "::1", port: "456"},
		{input: "[::1]", defaultHost: "", defaultPort: "123", host: "::1", port: "123"},
		{input: ":456", defaultHost: "1.2.3.4", defaultPort: "", host: "1.2.3.4", port: "456"},
		{input: "xyz.rds.amazonaws.com", defaultHost: "", defaultPort: "123", host: "xyz.rds.amazonaws.com", port: "123"},
		{input: "xyz.rds.amazonaws.com:123", defaultHost: "", defaultPort: "", host: "xyz.rds.amazonaws.com", port: "123"},
		{input: "", defaultHost: "localhost", defaultPort: "1433", host: "localhost", port: "1433"},
	}

	for _, testcase := range tests {
		t.Run(testcase.input, func(t *testing.T) {
			t.Parallel()

			addr, err := SplitHostPortDefault(testcase.input, testcase.defaultHost, testcase.defaultPort)
			assert.NoError(t, err)
			assert.Equal(t, testcase.host, addr.Host)
			assert.Equal(t, testcase.port, addr.Port)
		})
	}
}

func TestSplitHostPortDefault_Invalid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		input       string
		defaultHost string
		defaultPort string
	}{
		{
			name:        "malformed IPv6 address",
			input:       "[::1",
			defaultHost: "localhost",
			defaultPort: "8080",
		},
	}

	for _, testcase := range tests {
		t.Run(testcase.name, func(t *testing.T) {
			t.Parallel()

			addr, err := SplitHostPortDefault(testcase.input, testcase.defaultHost, testcase.defaultPort)
			assert.NoError(t, err)
			assert.Equal(t, testcase.defaultHost, addr.Host)
			assert.Equal(t, testcase.defaultPort, addr.Port)
		})
	}
}
