package outbound

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestXHTTPUserAgent(t *testing.T) {
	for _, tt := range []struct {
		tls         bool
		alpn        []string
		fingerprint string
		want        string
	}{
		{true, nil, "firefox", "firefox"},
		{true, []string{"h2"}, "firefox120", "firefox"},
		{true, []string{"h3", "h2"}, "safari", "safari"},
		{true, nil, "chrome", ""},
		{true, nil, "ios", ""},
		{true, nil, "none", ""},
		{true, nil, "", ""},
		{true, []string{"h3"}, "firefox", ""}, // the QUIC handshake has no fingerprint
		{false, nil, "firefox", ""},
	} {
		require.Equal(t, tt.want, xhttpUserAgent(tt.tls, tt.alpn, tt.fingerprint, nil), "%+v", tt)
	}
}

func TestXHTTPUserAgentRestls(t *testing.T) {
	for fingerprint, want := range map[string]string{
		"firefox":    "firefox",
		"safari":     "safari",
		"firefox120": "", // Restls does not know it and sends the ClientHello of Chrome
		"":           "",
	} {
		config, err := RestlsOptions{Password: "password", VersionHint: "tls13"}.Parse("example.com", fingerprint)
		require.NoError(t, err)
		require.Equal(t, want, xhttpUserAgent(true, nil, fingerprint, config), fingerprint)
	}
}
