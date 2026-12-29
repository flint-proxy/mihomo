package sing_tun

import (
	"testing"
	"time"
)

func newTestChecker(t *testing.T, retries ...time.Duration) (*interfaceOptionsChecker, chan struct{}) {
	runs := make(chan struct{}, 100)
	c := &interfaceOptionsChecker{check: func() (retry time.Duration) {
		if len(retries) > 0 {
			retry, retries = retries[0], retries[1:]
		}
		runs <- struct{}{}
		return retry
	}}
	t.Cleanup(c.close)
	return c, runs
}

func waitCheck(t *testing.T, runs chan struct{}) {
	t.Helper()
	select {
	case <-runs:
	case <-time.After(5 * time.Second):
		t.Fatal("the check did not run")
	}
}

func noCheck(t *testing.T, runs chan struct{}) {
	t.Helper()
	select {
	case <-runs:
		t.Fatal("unexpected check")
	case <-time.After(2 * interfaceOptionsDelay):
	}
}

func TestInterfaceOptionsCheckerRetriesWithoutRequest(t *testing.T) {
	c, runs := newTestChecker(t, 10*time.Millisecond)
	c.start()
	waitCheck(t, runs)
	waitCheck(t, runs)
	noCheck(t, runs)
}

func TestInterfaceOptionsCheckerRequestBeatsRetry(t *testing.T) {
	c, runs := newTestChecker(t, time.Hour)
	c.start()
	waitCheck(t, runs)
	c.schedule()
	waitCheck(t, runs)
}

func TestInterfaceOptionsCheckerSteadyRequests(t *testing.T) {
	c, runs := newTestChecker(t)
	c.start()
	waitCheck(t, runs)
	ticker := time.NewTicker(interfaceOptionsDelay / 20)
	defer ticker.Stop()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case <-ticker.C:
			c.schedule()
		case <-runs:
			return
		case <-deadline:
			t.Fatal("requests kept putting the check off")
		}
	}
}

func TestInterfaceOptionsCheckerOnlyWhileStarted(t *testing.T) {
	c, runs := newTestChecker(t)
	c.schedule()
	noCheck(t, runs)
	c.start()
	waitCheck(t, runs)
	c.schedule()
	c.close()
	c.schedule()
	noCheck(t, runs)
}

func TestInterfaceOptionsCheckerCloseWaits(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	c := &interfaceOptionsChecker{check: func() time.Duration {
		close(entered)
		<-release
		return time.Millisecond
	}}
	go c.start()
	<-entered
	closed := make(chan struct{})
	go func() {
		c.close()
		close(closed)
	}()
	select {
	case <-closed:
		t.Fatal("close did not wait for the running check")
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("close hangs")
	}
	time.Sleep(20 * time.Millisecond) // a second check would close entered again and panic
}
