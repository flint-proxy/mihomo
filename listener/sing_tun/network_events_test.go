//go:build linux || windows || darwin

package sing_tun

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	tun "github.com/metacubex/sing-tun"
	"github.com/metacubex/sing/common/control"
	"github.com/metacubex/sing/common/logger"
	"github.com/metacubex/sing/common/x/list"
)

// fakeNetworkMonitor has the events a test gives it.
type fakeNetworkMonitor struct {
	mu        sync.Mutex
	callbacks list.List[tun.NetworkUpdateCallback]
}

func (m *fakeNetworkMonitor) Start() error { return nil }
func (m *fakeNetworkMonitor) Close() error { return nil }

func (m *fakeNetworkMonitor) RegisterCallback(callback tun.NetworkUpdateCallback) *list.Element[tun.NetworkUpdateCallback] {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.callbacks.PushBack(callback)
}

func (m *fakeNetworkMonitor) UnregisterCallback(element *list.Element[tun.NetworkUpdateCallback]) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.callbacks.Remove(element)
}

func (m *fakeNetworkMonitor) emit() {
	m.mu.Lock()
	callbacks := m.callbacks.Array()
	m.mu.Unlock()
	for _, callback := range callbacks {
		callback()
	}
}

// countingFinder counts the checks: each begins with an update of the interfaces.
type countingFinder struct {
	control.InterfaceFinder
	updates atomic.Int32
}

func (f *countingFinder) Update() error {
	f.updates.Add(1)
	return f.InterfaceFinder.Update()
}

// The default interface is checked while events keep coming, as they do on macOS
// when dials bound to an unplugged interface fail (MetaCubeX/mihomo#3530).
func TestDefaultInterfaceCheckedDuringSteadyEvents(t *testing.T) {
	network := &fakeNetworkMonitor{}
	finder := &countingFinder{InterfaceFinder: DefaultInterfaceFinder}
	monitor, err := tun.NewDefaultInterfaceMonitor(newSpacedNetworkMonitor(network), logger.NOP(), tun.DefaultInterfaceMonitorOptions{InterfaceFinder: finder})
	if err != nil {
		t.Fatal(err)
	}
	if err = monitor.Start(); err != nil {
		t.Fatal(err)
	}
	defer monitor.Close()

	started := finder.updates.Load()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); <-ticker.C {
		network.emit()
		if finder.updates.Load() >= started+2 {
			return
		}
	}
	t.Fatalf("%d checks during ten seconds of events", finder.updates.Load()-started)
}

func TestEventSpacer(t *testing.T) {
	const gap = 300 * time.Millisecond
	var events atomic.Int32
	s := &eventSpacer{callback: func() { events.Add(1) }, gap: gap}
	expect := func(want int32, when string) {
		t.Helper()
		if got := events.Load(); got != want {
			t.Fatalf("%s: %d events passed on, want %d", when, got, want)
		}
	}

	for i := 0; i < 5; i++ {
		s.event()
	}
	expect(1, "burst")
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(gap / 20) {
		s.mu.Lock()
		quiet := s.timer == nil
		s.mu.Unlock()
		if quiet {
			break
		}
	}
	expect(2, "after the burst")

	s.event()
	expect(3, "after a quiet time")
	s.event()
	s.close()
	s.event()
	time.Sleep(2 * gap)
	expect(3, "closed")
}
