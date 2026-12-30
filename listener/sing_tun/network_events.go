package sing_tun

import (
	"sync"
	"time"

	tun "github.com/metacubex/sing-tun"
	"github.com/metacubex/sing/common/x/list"
)

// defaultInterfaceEventGap has to be longer than the second the default
// interface monitor of sing-tun waits after the last event before it checks.
const defaultInterfaceEventGap = 1500 * time.Millisecond

// spacedNetworkMonitor is the network monitor as the default interface monitor
// sees it. That one starts its delay again on every event, and on macOS each
// failed route lookup is an event too: when the default interface goes away,
// the failing dials bound to it keep the delay from ever running out and the
// monitor stays on the dead interface. Here events come at least
// defaultInterfaceEventGap apart, so a check always fits in between.
type spacedNetworkMonitor struct {
	tun.NetworkUpdateMonitor

	mu     sync.Mutex
	spaced map[*list.Element[tun.NetworkUpdateCallback]]*eventSpacer
}

func newSpacedNetworkMonitor(monitor tun.NetworkUpdateMonitor) *spacedNetworkMonitor {
	return &spacedNetworkMonitor{
		NetworkUpdateMonitor: monitor,
		spaced:               make(map[*list.Element[tun.NetworkUpdateCallback]]*eventSpacer),
	}
}

func (m *spacedNetworkMonitor) RegisterCallback(callback tun.NetworkUpdateCallback) *list.Element[tun.NetworkUpdateCallback] {
	spacer := &eventSpacer{callback: callback, gap: defaultInterfaceEventGap}
	m.mu.Lock()
	defer m.mu.Unlock()
	element := m.NetworkUpdateMonitor.RegisterCallback(spacer.event)
	m.spaced[element] = spacer
	return element
}

func (m *spacedNetworkMonitor) UnregisterCallback(element *list.Element[tun.NetworkUpdateCallback]) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.NetworkUpdateMonitor.UnregisterCallback(element)
	if spacer := m.spaced[element]; spacer != nil {
		spacer.close()
		delete(m.spaced, element)
	}
}

// eventSpacer passes an event on at once if the last one was passed on at least
// gap ago. The events that come sooner become one at the end of the gap, so the
// last event of a burst is never lost.
type eventSpacer struct {
	callback func() // called with mu held
	gap      time.Duration

	mu      sync.Mutex
	timer   *time.Timer // not nil during the gap
	pending bool
	closed  bool
}

func (s *eventSpacer) event() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	if s.timer != nil {
		s.pending = true
		return
	}
	s.pass()
}

func (s *eventSpacer) pass() {
	s.pending = false
	s.callback()
	s.timer = time.AfterFunc(s.gap, s.gapEnded)
}

func (s *eventSpacer) gapEnded() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.timer = nil
	if s.pending {
		s.pass()
	}
}

// close returns when no callback runs and none will.
func (s *eventSpacer) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	if s.timer != nil {
		s.timer.Stop()
	}
}
