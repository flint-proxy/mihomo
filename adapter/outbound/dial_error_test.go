package outbound

import (
	"context"
	"net/netip"
	"testing"
	"time"

	C "github.com/metacubex/mihomo/constant"

	"github.com/stretchr/testify/require"
)

// A group tells a dead node by the error of its dials, so it has to survive the
// message put around it.
func TestDialErrorKeepsItsCause(t *testing.T) {
	const id = "b831381d-6324-4d53-ad4f-8cda48b30811"
	vless, err := NewVless(VlessOption{Name: "vless", Server: "127.0.0.1", Port: 1, UUID: id, UDP: true})
	require.NoError(t, err)
	vmess, err := NewVmess(VmessOption{Name: "vmess", Server: "127.0.0.1", Port: 1, UUID: id, Cipher: "auto", UDP: true})
	require.NoError(t, err)

	expired, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	target := netip.MustParseAddr("192.0.2.1")
	for _, node := range []C.ProxyAdapter{vless, vmess} {
		_, err := node.DialContext(expired, &C.Metadata{NetWork: C.TCP, DstIP: target, DstPort: 443})
		require.ErrorIs(t, err, context.DeadlineExceeded, "%s tcp", node.Name())
		_, err = node.ListenPacketContext(expired, &C.Metadata{NetWork: C.UDP, DstIP: target, DstPort: 443})
		require.ErrorIs(t, err, context.DeadlineExceeded, "%s udp", node.Name())
	}
}
