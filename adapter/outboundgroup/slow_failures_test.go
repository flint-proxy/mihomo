package outboundgroup

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	C "github.com/metacubex/mihomo/constant"
	P "github.com/metacubex/mihomo/constant/provider"

	"github.com/stretchr/testify/require"
)

// fakeNode fails every dial with err, or connects when err is nil.
type fakeNode struct {
	C.Proxy
	name string
	typ  C.AdapterType
	err  error
	dead atomic.Bool
}

type fakeConn struct{ C.Conn }

func (fakeConn) AppendToChains(C.ProxyAdapter) {}

func (n *fakeNode) Name() string                      { return n.name }
func (n *fakeNode) Type() C.AdapterType               { return n.typ }
func (n *fakeNode) AliveForTestUrl(string) bool       { return !n.dead.Load() }
func (n *fakeNode) LastDelayForTestUrl(string) uint16 { return 100 }
func (n *fakeNode) DialContext(context.Context, *C.Metadata) (C.Conn, error) {
	if n.err != nil {
		return nil, n.err
	}
	return fakeConn{}, nil
}
func (n *fakeNode) ListenPacketContext(context.Context, *C.Metadata) (C.PacketConn, error) {
	return nil, n.err
}

// fakeNodes counts the health checks, which find the nodes with an error dead.
type fakeNodes struct {
	urlTestProvider
	checks atomic.Int32
}

func (p *fakeNodes) HealthCheck() {
	p.checks.Add(1)
	for _, proxy := range p.proxies {
		node := proxy.(*fakeNode)
		node.dead.Store(node.err != nil)
	}
}

func newFakeNodes(nodes ...*fakeNode) *fakeNodes {
	p := &fakeNodes{urlTestProvider: urlTestProvider{version: 1}}
	for _, node := range nodes {
		p.proxies = append(p.proxies, node)
	}
	return p
}

// slowGroups are the groups with a health check, with the default timeout and
// max-failed-times.
func slowGroups(t *testing.T, p *fakeNodes) map[string]C.ProxyAdapter {
	t.Helper()
	option := GroupCommonOption{Name: "group", URL: "https://test.invalid", TestTimeout: 5000, MaxFailedTimes: 5}
	providers := []P.ProxyProvider{p}
	fallback, err := NewFallback(option, FallbackOption{}, p.proxies[0], providers)
	require.NoError(t, err)
	urlTest, err := NewURLTest(option, URLTestOption{}, p.proxies[0], providers)
	require.NoError(t, err)
	loadBalance, err := NewLoadBalance(option, LoadBalanceOption{Strategy: "round-robin"}, p.proxies[0], providers)
	require.NoError(t, err)
	return map[string]C.ProxyAdapter{"fallback": fallback, "url-test": urlTest, "load-balance": loadBalance}
}

func forEachSlowGroup(t *testing.T, nodes func() []*fakeNode, run func(t *testing.T, g C.ProxyAdapter, p *fakeNodes)) {
	for _, name := range []string{"fallback", "url-test", "load-balance"} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p := newFakeNodes(nodes()...)
				run(t, slowGroups(t, p)[name], p)
			})
		})
	}
}

func dialTCP(g C.ProxyAdapter) error {
	_, err := g.DialContext(context.Background(), &C.Metadata{NetWork: C.TCP})
	synctest.Wait()
	return err
}

func dialUDP(g C.ProxyAdapter) error {
	_, err := g.ListenPacketContext(context.Background(), &C.Metadata{NetWork: C.UDP})
	synctest.Wait()
	return err
}

func deadNode() *fakeNode {
	return &fakeNode{name: "dead", typ: C.Vless, err: context.DeadlineExceeded}
}

func TestSlowFailuresLeaveADeadNode(t *testing.T) {
	for network, dial := range map[string]func(C.ProxyAdapter) error{"tcp": dialTCP, "udp": dialUDP} {
		t.Run(network, func(t *testing.T) {
			nodes := func() []*fakeNode { return []*fakeNode{deadNode()} }
			forEachSlowGroup(t, nodes, func(t *testing.T, g C.ProxyAdapter, p *fakeNodes) {
				require.Error(t, dial(g))
				require.EqualValues(t, 0, p.checks.Load())
				time.Sleep(7 * time.Second)
				require.Error(t, dial(g))
				require.EqualValues(t, 1, p.checks.Load())
			})
		})
	}
}

func TestFallbackMovesToItsSpareAfterSlowFailures(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newFakeNodes(deadNode(), &fakeNode{name: "spare", typ: C.Vless})
		g := slowGroups(t, p)["fallback"]
		require.Error(t, dialTCP(g))
		time.Sleep(7 * time.Second)
		require.Error(t, dialTCP(g))
		require.NoError(t, dialTCP(g))
		require.Equal(t, "spare", g.(*Fallback).Now())
	})
}

func TestAWorkingNodeDoesNotHideADeadOne(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newFakeNodes(deadNode(), &fakeNode{name: "alive", typ: C.Vless})
		g := slowGroups(t, p)["load-balance"]
		for i := 0; i < 4; i++ { // round-robin: each node in turn
			_ = dialTCP(g)
			time.Sleep(3500 * time.Millisecond)
		}
		require.EqualValues(t, 1, p.checks.Load())
		require.NoError(t, dialTCP(g))
		require.NoError(t, dialTCP(g))
	})
}

func TestUDPRefusedByANodeTestsNothing(t *testing.T) {
	nodes := func() []*fakeNode {
		return []*fakeNode{{name: "tcp-only", typ: C.Socks5, err: errors.New("command not supported")}}
	}
	forEachSlowGroup(t, nodes, func(t *testing.T, g C.ProxyAdapter, p *fakeNodes) {
		for i := 0; i < 10; i++ {
			require.Error(t, dialUDP(g))
			time.Sleep(6 * time.Second)
		}
		require.EqualValues(t, 0, p.checks.Load())
	})
}

func TestSlowFailureRuns(t *testing.T) {
	const window = 5 * time.Second
	for _, tt := range []struct {
		name  string
		pause time.Duration
		times int
		tests int
	}{
		{"within the window", 4 * time.Second, 2, 0},
		{"past the window", 7 * time.Second, 2, 1},
		{"too far apart", 11 * time.Second, 5, 0},
		{"a long outage: at failure 2, then after every 5", 7 * time.Second, 12, 3},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var s slowFailures
				node := deadNode()
				tests := 0
				for i := 0; i < tt.times; i++ {
					if s.failed(node, window, 5, false) {
						tests++
					}
					time.Sleep(tt.pause)
				}
				require.Equal(t, tt.tests, tests)
			})
		})
	}
}

func TestAConnectionEndsTheRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var s slowFailures
		node := deadNode()
		require.False(t, s.failed(node, 5*time.Second, 5, false))
		s.connected(node)
		time.Sleep(7 * time.Second)
		require.False(t, s.failed(node, 5*time.Second, 5, false))
	})
}

func TestCanceledAndDirectDialsDoNotCount(t *testing.T) {
	for name, node := range map[string]*fakeNode{
		"canceled": {name: "node", typ: C.Vless, err: context.Canceled},
		"direct":   {name: "node", typ: C.Direct, err: context.DeadlineExceeded},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p := newFakeNodes(node)
				g := slowGroups(t, p)["fallback"]
				for i := 0; i < 3; i++ {
					require.Error(t, dialTCP(g))
					time.Sleep(7 * time.Second)
				}
				require.EqualValues(t, 0, p.checks.Load())
			})
		})
	}
}

func TestAFailureDuringATestCountsAfterIt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const window = 5 * time.Second
		var s slowFailures
		node := deadNode()
		require.False(t, s.failed(node, window, 5, false))
		time.Sleep(7 * time.Second)
		require.False(t, s.failed(node, window, 5, true))
		time.Sleep(7 * time.Second)
		require.True(t, s.failed(node, window, 5, false))
	})
}

func TestAConnectionDropsTheRunsThatAreOver(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var s slowFailures
		s.failed(deadNode(), 5*time.Second, 5, false)
		time.Sleep(slowFailureGap + time.Second)
		s.connected(deadNode())
		require.Empty(t, s.runs)
	})
}
