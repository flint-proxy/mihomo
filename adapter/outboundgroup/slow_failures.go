package outboundgroup

import (
	"context"
	"errors"
	"net"
	"sync"
	"time"

	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/log"
)

// slowFailureGap is the longest pause between two failures of one run.
const slowFailureGap = 10 * time.Second

// slowFailures finds a dead node when there is little traffic. A dial to a
// server that does not answer fails only when it times out, so the
// max-failed-times failures onDialFailed waits for never gather within the
// timeout of the group, and it would stay on the node until the next scheduled
// health check.
type slowFailures struct {
	mux  sync.Mutex
	runs map[C.Proxy]*failureRun // by instance: providers may repeat a name
}

// failureRun is the failures of one node in a row.
type failureRun struct {
	first  time.Time
	last   time.Time
	count  int
	tested bool
}

// failed adds a failure of node and reports whether the group should test its
// nodes now: at the second failure of a run that has outlasted window, later in
// the same run only after every maxFailed failures, or a long outage would keep
// the group testing. While a test is running, which may be past this node, the
// failure only adds up.
func (s *slowFailures) failed(node C.Proxy, window time.Duration, maxFailed int, testing bool) bool {
	s.mux.Lock()
	defer s.mux.Unlock()

	now := time.Now()
	s.expire(now)
	run := s.runs[node]
	if run == nil {
		if s.runs == nil {
			s.runs = make(map[C.Proxy]*failureRun)
		}
		run = &failureRun{first: now}
		s.runs[node] = run
	}
	run.last = now
	run.count++

	needed := 2
	if run.tested {
		needed = max(needed, maxFailed)
	}
	if testing || run.count < needed || now.Sub(run.first) <= window {
		return false
	}
	run.tested = true
	run.count = 0
	return true
}

func (s *slowFailures) connected(node C.Proxy) {
	s.mux.Lock()
	delete(s.runs, node)
	s.expire(time.Now())
	s.mux.Unlock()
}

// expire drops the runs that are over, and with them nodes a provider may have
// replaced since.
func (s *slowFailures) expire(now time.Time) {
	for node, run := range s.runs {
		if now.Sub(run.last) > slowFailureGap {
			delete(s.runs, node)
		}
	}
}

// onNodeFailed is told of every failed TCP dial, beside onDialFailed.
func (gb *GroupBase) onNodeFailed(proxy C.Proxy, err error, healthCheck func()) {
	switch proxy.Type() {
	case C.Direct, C.Compatible, C.Reject, C.RejectDrop, C.Pass:
		return
	}
	// a dial its caller gave up on says nothing about the node
	if errors.Is(err, C.ErrNotSupport) || errors.Is(err, context.Canceled) {
		return
	}
	if gb.slowFailures.failed(proxy, time.Duration(gb.testTimeout)*time.Millisecond, gb.maxFailedTimes, gb.failedTesting.Load()) {
		log.Warnln("because %s of %s keeps failing, activate health check", proxy.Name(), gb.Name())
		go healthCheck()
	}
}

// onNodeFailedUDP is told of every failed UDP dial. Only one that timed out
// counts: a node that refuses UDP, or a name that does not resolve, leaves its
// TCP as it is, which is what the health check tests.
func (gb *GroupBase) onNodeFailedUDP(proxy C.Proxy, err error, healthCheck func()) {
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &netErr) && netErr.Timeout() {
		gb.onNodeFailed(proxy, err, healthCheck)
	}
}

// onNodeConnected ends the run of a node that a TCP connection got through.
func (gb *GroupBase) onNodeConnected(proxy C.Proxy) {
	gb.slowFailures.connected(proxy)
}
