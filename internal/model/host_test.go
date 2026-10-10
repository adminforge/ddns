package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHost_GenerateAndSetToken(t *testing.T) {
	h1 := &Host{Hostname: "myhost"}
	h1.GenerateAndSetToken()
	assert.NotEmpty(t, h1.Token)
	assert.Len(t, h1.Token, 40) // SHA-1 hex string length

	h2 := &Host{Hostname: "myhost2"}
	h2.GenerateAndSetToken()
	assert.NotEmpty(t, h2.Token)
	assert.NotEqual(t, h1.Token, h2.Token)
}

func TestHost_IsIPv4(t *testing.T) {
	hV4 := &Host{Ip: "192.168.1.1"}
	assert.True(t, hV4.IsIPv4())

	hV6 := &Host{Ip: "2001:db8::1"}
	assert.False(t, hV6.IsIPv4())
}

func TestIsValidHostname(t *testing.T) {
	cases := []struct {
		input    string
		expected string
		valid    bool
	}{
		{"myhost", "myhost", true},
		{"My-Host-1", "my-host-1", true},
		{"host.sub", "host.sub", false},
		{"-invalid", "-invalid", false},
		{"invalid-", "invalid-", false},
		{"", "", false},
	}

	for _, tc := range cases {
		normalized, valid := IsValidHostname(tc.input)
		assert.Equal(t, tc.expected, normalized)
		assert.Equal(t, tc.valid, valid)
	}
}
