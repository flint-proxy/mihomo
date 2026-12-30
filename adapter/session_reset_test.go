package adapter

import (
	"testing"

	C "github.com/metacubex/mihomo/constant"

	"github.com/stretchr/testify/require"
)

// The wrapper around every parsed outbound must not hide its ResetSession.
func TestParsedProxyKeepsSessionResetter(t *testing.T) {
	for typ, want := range map[string]bool{"hysteria2": true, "tuic": true, "hysteria": true, "socks5": false} {
		proxy, err := ParseProxy(map[string]any{
			"name": typ, "type": typ, "server": "127.0.0.1", "port": 443,
			"uuid": "b831381d-6324-4d53-ad4f-8cda48b30811", "password": "password",
			"up": "10 Mbps", "down": "10 Mbps",
		})
		require.NoError(t, err, typ)
		resetter, ok := proxy.Adapter().(C.SessionResetter)
		require.Equal(t, want, ok, typ)
		if ok {
			resetter.ResetSession("test")
		}
		require.NoError(t, proxy.Close(), typ)
	}
}
