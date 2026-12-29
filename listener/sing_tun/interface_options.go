package sing_tun

import (
	"sync"
	"time"
)

const interfaceOptionsDelay = 200 * time.Millisecond

// interfaceOptionsChecker runs check shortly after it is asked to. Requests that
// come before the check starts share it, so a steady flow of them cannot put it
// off. check returns how long to wait before it has to run again even if nothing
// asks for it, or zero.
type interfaceOptionsChecker struct {
	check func() time.Duration

	runMu   sync.Mutex // one check at a time
	mu      sync.Mutex
	started bool
	pending bool
	timer   *time.Timer
}

// start runs the first check. Requests before start are dropped: what check
// reads is still being set up.
func (c *interfaceOptionsChecker) start() {
	c.mu.Lock()
	c.started = true
	c.pending = true
	c.mu.Unlock()
	c.run()
}

func (c *interfaceOptionsChecker) schedule() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.started || c.pending {
		return
	}
	c.pending = true
	c.arm(interfaceOptionsDelay)
}

func (c *interfaceOptionsChecker) run() {
	c.runMu.Lock()
	defer c.runMu.Unlock()
	c.mu.Lock()
	if !c.started {
		c.mu.Unlock()
		return
	}
	c.pending = false
	c.mu.Unlock()

	retry := c.check()

	c.mu.Lock()
	defer c.mu.Unlock()
	if retry > 0 && c.started && !c.pending { // a pending check comes sooner
		c.arm(retry)
	}
}

func (c *interfaceOptionsChecker) arm(delay time.Duration) {
	if c.timer != nil {
		c.timer.Stop()
	}
	c.timer = time.AfterFunc(delay, c.run)
}

// close returns when no check runs and none will.
func (c *interfaceOptionsChecker) close() {
	c.mu.Lock()
	c.started = false
	if c.timer != nil {
		c.timer.Stop()
	}
	c.mu.Unlock()
	c.runMu.Lock()
	defer c.runMu.Unlock()
}
