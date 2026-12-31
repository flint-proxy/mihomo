package outbound

import (
	"net"
	"net/netip"
	"testing"

	N "github.com/metacubex/mihomo/common/net"
	C "github.com/metacubex/mihomo/constant"

	"github.com/stretchr/testify/require"
)

func TestXUDPGlobalID(t *testing.T) {
	source := &net.UDPAddr{IP: net.IPv4(192, 0, 2, 1), Port: 51823}
	flow := func(kind C.Type, raw net.Addr) *C.Metadata {
		return &C.Metadata{Type: kind, SrcIP: netip.MustParseAddr("192.0.2.1"), SrcPort: 51823, RawSrcAddr: raw}
	}
	first := flow(C.TUNNEL, N.NewCustomAddr("Tunnel", "127.0.0.1:1|192.0.2.1:51823", source))
	second := flow(C.TUNNEL, N.NewCustomAddr("Tunnel", "127.0.0.1:2|192.0.2.1:51823", source))
	require.Equal(t, xudpGlobalID(first), xudpGlobalID(first))
	require.NotEqual(t, xudpGlobalID(first), xudpGlobalID(second))
	// any other inbound keeps the ID of the client address
	require.Equal(t, xudpGlobalID(flow(C.SOCKS5, source)), xudpGlobalID(flow(C.TPROXY, first.RawSrcAddr)))
	// the TProxy listener has a session of its own for DNS
	data, dns, otherDNS := flow(C.TPROXY, source), flow(C.TPROXY, source), flow(C.TPROXY, source)
	data.DstPort, dns.DstPort, otherDNS.DstPort = 443, 53, 53
	otherDNS.DstIP = netip.MustParseAddr("198.51.100.1")
	require.Equal(t, xudpGlobalID(flow(C.SOCKS5, source)), xudpGlobalID(data))
	require.NotEqual(t, xudpGlobalID(data), xudpGlobalID(dns))
	require.Equal(t, xudpGlobalID(dns), xudpGlobalID(otherDNS))
	socksDNS := flow(C.SOCKS5, source)
	socksDNS.DstPort = 53
	require.Equal(t, xudpGlobalID(data), xudpGlobalID(socksDNS))
	require.Zero(t, xudpGlobalID(&C.Metadata{Type: C.TUNNEL, RawSrcAddr: source}))
}
