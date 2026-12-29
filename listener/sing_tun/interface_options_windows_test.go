//go:build windows

package sing_tun

import (
	"errors"
	"net"
	"os"
	"os/exec"
	"strconv"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func resetInterfaceOptionState() {
	interfaceOptionState.Lock()
	interfaceOptionState.forwardingWarned = nil
	interfaceOptionState.weakHostRetry = nil
	interfaceOptionState.nowFn = nil
	interfaceOptionState.Unlock()
}

func TestInterfaceOptionState(t *testing.T) {
	resetInterfaceOptionState()
	t.Cleanup(resetInterfaceOptionState)

	now := time.Unix(1000, 0)
	interfaceOptionState.nowFn = func() time.Time { return now }

	key := interfaceOptionKey{index: 10, family: windows.AF_INET6}
	if !markForwardingWarned(key) {
		t.Fatal("first forwarding warning should be recorded")
	}
	if markForwardingWarned(key) {
		t.Fatal("forwarding warning should only be recorded once")
	}

	clearForwardingWarned(key)
	if !markForwardingWarned(key) {
		t.Fatal("forwarding enabled again should be warned about again")
	}

	// Runtime WeakHostSend re-enablement (e.g. Teredo qualifying after startup) must be allowed again.
	for i := 0; i < weakHostBurstLimit-1; i++ {
		if weakHostDisableWait(key) != 0 {
			t.Fatalf("attempt %d should be allowed", i+1)
		}
		recordWeakHostDisableResult(key, nil)
		now = now.Add(500 * time.Millisecond)
	}

	// Hitting burst limit inside burst window enforces cooldown to avoid tug-of-war spinning.
	if weakHostDisableWait(key) != 0 {
		t.Fatal("final attempt before burst cooldown should be allowed")
	}
	recordWeakHostDisableResult(key, nil)
	if weakHostDisableWait(key) == 0 {
		t.Fatal("should be rate-limited after burst limit")
	}

	now = now.Add(weakHostBurstCooldown)
	if weakHostDisableWait(key) != 0 {
		t.Fatal("should be allowed again after burst cooldown")
	}

	// Errors back off for weakHostErrorCooldown.
	recordWeakHostDisableResult(key, errors.New("access denied"))
	if weakHostDisableWait(key) == 0 {
		t.Fatal("should back off after error")
	}
	now = now.Add(weakHostErrorCooldown)
	if weakHostDisableWait(key) != 0 {
		t.Fatal("should retry after error cooldown")
	}
}

func TestGetIPInterfaceRow(t *testing.T) {
	ifaces, err := net.Interfaces()
	if err != nil {
		t.Fatal(err)
	}
	var checked int
	for _, netInterface := range ifaces {
		row, err := getIPInterfaceRow(windows.AF_INET, uint32(netInterface.Index))
		if err != nil {
			continue
		}
		if row.Family != windows.AF_INET {
			t.Errorf("unexpected family: got %d, want %d", row.Family, windows.AF_INET)
		}
		if row.InterfaceIndex != uint32(netInterface.Index) {
			t.Errorf("unexpected index: got %d, want %d", row.InterfaceIndex, netInterface.Index)
		}
		checked++
	}
	if checked == 0 {
		t.Skip("no IPv4 interfaces returned by GetIpInterfaceEntry")
	}
}

func TestCheckPlatformInterfaceOptionsNoop(t *testing.T) {
	resetInterfaceOptionState()
	t.Cleanup(resetInterfaceOptionState)

	checkPlatformInterfaceOptions("MetaNoSuchTun", "", 0)
	checkPlatformInterfaceOptions("MetaNoSuchTun", "MetaNoSuchTun", 0)
	checkPlatformInterfaceOptions("MetaNoSuchTun", "no-such-interface", 0)

	interfaceOptionState.Lock()
	defer interfaceOptionState.Unlock()
	if len(interfaceOptionState.forwardingWarned) != 0 {
		t.Fatal("no forwarding warning should be recorded for empty or nonexistent interfaces")
	}
}

func TestInterfaceFamilyName(t *testing.T) {
	if got := interfaceFamilyName(windows.AF_INET); got != "IPv4" {
		t.Fatalf("unexpected IPv4 name: %s", got)
	}
	if got := interfaceFamilyName(windows.AF_INET6); got != "IPv6" {
		t.Fatalf("unexpected IPv6 name: %s", got)
	}
}

// Changes the options of the loopback interface, so it only runs when asked to,
// as administrator.
func TestWeakHostSendOnSystem(t *testing.T) {
	if os.Getenv("TEST_WEAK_HOST_SEND") == "" {
		t.Skip("TEST_WEAK_HOST_SEND is not set")
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		t.Fatal(err)
	}
	var loopback net.Interface
	for _, netInterface := range ifaces {
		if netInterface.Flags&net.FlagLoopback != 0 {
			loopback = netInterface
		}
	}
	if loopback.Index == 0 {
		t.Fatal("no loopback interface")
	}
	index := uint32(loopback.Index)

	for _, tt := range []struct {
		name   string
		family uint16
	}{{"ipv4", windows.AF_INET}, {"ipv6", windows.AF_INET6}} {
		t.Run(tt.name, func(t *testing.T) {
			resetInterfaceOptionState()
			t.Cleanup(resetInterfaceOptionState)
			now := time.Unix(1000, 0)
			interfaceOptionState.nowFn = func() time.Time { return now }

			set := func(value string) {
				t.Helper()
				out, err := exec.Command("netsh", "interface", tt.name, "set", "interface",
					strconv.Itoa(loopback.Index), "weakhostsend="+value, "store=active").CombinedOutput()
				if err != nil {
					t.Fatalf("netsh: %s: %s", err, out)
				}
			}
			enabled := func() bool {
				t.Helper()
				row, err := getIPInterfaceRow(tt.family, index)
				if err != nil {
					t.Fatal(err)
				}
				return row.WeakHostSend != 0
			}
			if enabled() {
				t.Cleanup(func() { set("enabled") })
			} else {
				t.Cleanup(func() { set("disabled") })
			}

			for i := 0; i < weakHostBurstLimit; i++ {
				set("enabled")
				if !enabled() {
					t.Fatal("netsh did not enable weak host send")
				}
				if retry := checkPlatformInterfaceOptions("", loopback.Name, loopback.Index); retry != 0 {
					t.Fatalf("attempt %d: unexpected retry in %s", i+1, retry)
				}
				if enabled() {
					t.Fatalf("attempt %d: weak host send is still enabled", i+1)
				}
			}

			// Enabled once more during the cooldown: left alone, but not forgotten.
			set("enabled")
			retry := checkPlatformInterfaceOptions("", loopback.Name, loopback.Index)
			if retry != weakHostBurstCooldown || !enabled() {
				t.Fatalf("retry in %s, enabled %v", retry, enabled())
			}
			now = now.Add(retry)
			if retry := checkPlatformInterfaceOptions("", loopback.Name, loopback.Index); retry != 0 || enabled() {
				t.Fatalf("after the cooldown: retry in %s, enabled %v", retry, enabled())
			}
		})
	}
}

func TestReadErrorRetry(t *testing.T) {
	_, err := getIPInterfaceRow(windows.AF_INET6, 0x7ffffff0)
	if err == nil {
		t.Fatal("options of an interface that does not exist")
	}
	if retry := readErrorRetry(err); retry != 0 {
		t.Fatalf("missing interface (%v): unexpected retry in %s", err, retry)
	}
	if retry := readErrorRetry(windows.ERROR_NOT_ENOUGH_MEMORY); retry != weakHostErrorCooldown {
		t.Fatalf("transient error: retry in %s", retry)
	}
}
