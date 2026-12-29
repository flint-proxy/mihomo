//go:build windows

package sing_tun

import (
	"errors"
	"net"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/metacubex/mihomo/log"

	"golang.org/x/sys/windows"
)

// Windows tcpip.sys ignores IP_UNICAST_IF and IPV6_UNICAST_IF for unicast
// destinations when the bound outbound interface has Forwarding or WeakHostSend
// enabled for that address family. In that state, mihomo's own DIRECT/outbound
// packets (TCP, UDP, and raw ICMP/ICMPv6) are routed by destination again and
// re-enter the TUN adapter, causing DIRECT timeouts or ICMP echo loops.
//
// In particular, Windows Teredo (e.g. qualified after boot or reload via DoSvc
// or Group Policy) dynamically enables IPv6 WeakHostSend in ActiveStore across
// interfaces at runtime without changing the default interface.
//
// WeakHostSend on the outbound/TUN interfaces can be safely disabled so
// interface binding works as intended, without touching unrelated interfaces
// such as Teredo or virtual switches. Forwarding may be required by Mobile
// Hotspot, ICS, or WSL mirrored networking, so we only warn about it, once each
// time it is enabled.

const (
	weakHostBurstWindow   = 10 * time.Second
	weakHostBurstLimit    = 3
	weakHostBurstCooldown = 10 * time.Second
	weakHostErrorCooldown = 60 * time.Second
)

var (
	iphlpapi                = windows.NewLazySystemDLL("iphlpapi.dll")
	procGetIpInterfaceEntry = iphlpapi.NewProc("GetIpInterfaceEntry")
	procSetIpInterfaceEntry = iphlpapi.NewProc("SetIpInterfaceEntry")
)

type interfaceOptionKey struct {
	index  uint32
	family uint16
}

type weakHostRetryState struct {
	nextAllowed time.Time
	windowStart time.Time
	burstCount  int
}

var interfaceOptionState struct {
	sync.Mutex
	forwardingWarned map[interfaceOptionKey]struct{}
	weakHostRetry    map[interfaceOptionKey]weakHostRetryState
	nowFn            func() time.Time
}

var checkPlatformMu sync.Mutex

func interfaceOptionNow() time.Time {
	if interfaceOptionState.nowFn != nil {
		return interfaceOptionState.nowFn()
	}
	return time.Now()
}

// checkPlatformInterfaceOptions returns how long to wait before weak host send,
// left enabled for now, may be disabled again, or zero.
func checkPlatformInterfaceOptions(tunName string, interfaceName string, interfaceIndex int) (retry time.Duration) {
	checkPlatformMu.Lock()
	defer checkPlatformMu.Unlock()
	if interfaceName != "" && interfaceName != tunName {
		if interfaceIndex <= 0 {
			if netInterface, err := net.InterfaceByName(interfaceName); err == nil {
				interfaceIndex = netInterface.Index
			} else {
				retry = weakHostErrorCooldown
			}
		}
	} else {
		interfaceIndex = 0
	}

	tunIndex := 0
	if tunName != "" {
		if tunInterface, err := net.InterfaceByName(tunName); err == nil {
			tunIndex = tunInterface.Index
		} else {
			retry = weakHostErrorCooldown
		}
	}

	if interfaceIndex <= 0 && tunIndex <= 0 {
		return retry
	}

	for _, family := range []uint16{windows.AF_INET, windows.AF_INET6} {
		if interfaceIndex > 0 {
			row, err := getIPInterfaceRow(family, uint32(interfaceIndex))
			if err == nil {
				retry = sooner(retry, handleWeakHostSend(row, "outbound", interfaceName))
				key := interfaceOptionKey{index: row.InterfaceIndex, family: family}
				if row.ForwardingEnabled == 0 {
					clearForwardingWarned(key)
				} else if markForwardingWarned(key) {
					log.Warnln("[TUN] %s forwarding is enabled on outbound interface %q (index %d). "+
						"Windows ignores interface binding in this state and routes the core's own connections back into the TUN, "+
						"which can break TUN connectivity. Disable forwarding on that interface, exclude the affected destinations with "+
						"`tun.route-exclude-address`, or share the TUN interface instead. See https://github.com/MetaCubeX/mihomo/issues/3186",
						interfaceFamilyName(family), interfaceName, interfaceIndex)
				}
			} else {
				retry = sooner(retry, readErrorRetry(err))
			}
		}

		if tunIndex > 0 && tunIndex != interfaceIndex {
			row, err := getIPInterfaceRow(family, uint32(tunIndex))
			if err == nil {
				retry = sooner(retry, handleWeakHostSend(row, "tun", tunName))
			} else {
				retry = sooner(retry, readErrorRetry(err))
			}
		}
	}
	return retry
}

// readErrorRetry returns when to read the options again after err. An interface
// without the address family, or one that is gone, has none to read.
func readErrorRetry(err error) time.Duration {
	if errors.Is(err, windows.ERROR_NOT_FOUND) || errors.Is(err, windows.ERROR_FILE_NOT_FOUND) {
		return 0
	}
	return weakHostErrorCooldown
}

// sooner returns the shorter of two waits, where zero is none.
func sooner(a, b time.Duration) time.Duration {
	if a == 0 || b == 0 {
		return max(a, b)
	}
	return min(a, b)
}

// handleWeakHostSend returns how long weak host send stays enabled before the
// next attempt, or zero when it is disabled.
func handleWeakHostSend(row windows.MibIpInterfaceRow, role string, name string) time.Duration {
	if row.WeakHostSend == 0 {
		return 0
	}
	key := interfaceOptionKey{index: row.InterfaceIndex, family: row.Family}
	if wait := weakHostDisableWait(key); wait > 0 {
		return wait
	}
	err := disableWeakHostSend(row)
	recordWeakHostDisableResult(key, err)
	if err != nil {
		log.Warnln("[TUN] failed to disable %s weak host send on %s interface %q (index %d): %s",
			interfaceFamilyName(row.Family), role, name, row.InterfaceIndex, err)
		return weakHostErrorCooldown
	}
	log.Infoln("[TUN] disabled %s weak host send on %s interface %q (index %d), as Windows otherwise ignores interface binding",
		interfaceFamilyName(row.Family), role, name, row.InterfaceIndex)
	return 0
}

// weakHostDisableWait returns how long the rate limit still holds, or zero.
func weakHostDisableWait(key interfaceOptionKey) time.Duration {
	interfaceOptionState.Lock()
	defer interfaceOptionState.Unlock()
	st, ok := interfaceOptionState.weakHostRetry[key]
	if !ok {
		return 0
	}
	return max(0, st.nextAllowed.Sub(interfaceOptionNow()))
}

func recordWeakHostDisableResult(key interfaceOptionKey, err error) {
	interfaceOptionState.Lock()
	defer interfaceOptionState.Unlock()
	if interfaceOptionState.weakHostRetry == nil {
		interfaceOptionState.weakHostRetry = make(map[interfaceOptionKey]weakHostRetryState)
	}
	now := interfaceOptionNow()
	st := interfaceOptionState.weakHostRetry[key]
	if err != nil {
		st.nextAllowed = now.Add(weakHostErrorCooldown)
		interfaceOptionState.weakHostRetry[key] = st
		return
	}
	if st.windowStart.IsZero() || now.Sub(st.windowStart) > weakHostBurstWindow {
		st.windowStart = now
		st.burstCount = 1
		st.nextAllowed = now
	} else {
		st.burstCount++
		if st.burstCount >= weakHostBurstLimit {
			st.nextAllowed = now.Add(weakHostBurstCooldown)
		} else {
			st.nextAllowed = now
		}
	}
	interfaceOptionState.weakHostRetry[key] = st
}

func markForwardingWarned(key interfaceOptionKey) bool {
	interfaceOptionState.Lock()
	defer interfaceOptionState.Unlock()
	if interfaceOptionState.forwardingWarned == nil {
		interfaceOptionState.forwardingWarned = make(map[interfaceOptionKey]struct{})
	}
	if _, ok := interfaceOptionState.forwardingWarned[key]; ok {
		return false
	}
	interfaceOptionState.forwardingWarned[key] = struct{}{}
	return true
}

// clearForwardingWarned lets the next time forwarding is enabled, as by turning
// Mobile Hotspot on again, be warned about.
func clearForwardingWarned(key interfaceOptionKey) {
	interfaceOptionState.Lock()
	defer interfaceOptionState.Unlock()
	delete(interfaceOptionState.forwardingWarned, key)
}

// MIB_IPINTERFACE_ROW aligns InterfaceLuid to 8 bytes, on 32-bit systems too,
// where Go aligns it to 4: there everything after Family is 4 bytes off in
// windows.MibIpInterfaceRow.
const (
	ipInterfaceRowLuid = 8
	ipInterfaceRowTail = unsafe.Sizeof(windows.MibIpInterfaceRow{}) - unsafe.Offsetof(windows.MibIpInterfaceRow{}.InterfaceLuid)
)

// callIPInterfaceEntry calls proc with row in the layout of the system.
func callIPInterfaceEntry(proc *windows.LazyProc, row *windows.MibIpInterfaceRow) uintptr {
	var native [(ipInterfaceRowLuid + ipInterfaceRowTail + 7) / 8]uint64
	base := unsafe.Pointer(&native)
	tail := (*[ipInterfaceRowTail]byte)(unsafe.Add(base, ipInterfaceRowLuid))
	rowTail := (*[ipInterfaceRowTail]byte)(unsafe.Pointer(&row.InterfaceLuid))
	*(*uint16)(base) = row.Family
	*tail = *rowTail
	ret, _, _ := proc.Call(uintptr(base))
	row.Family = *(*uint16)(base)
	*rowTail = *tail
	return ret
}

func getIPInterfaceRow(family uint16, index uint32) (windows.MibIpInterfaceRow, error) {
	row := windows.MibIpInterfaceRow{
		Family:         family,
		InterfaceIndex: index,
	}
	ret := callIPInterfaceEntry(procGetIpInterfaceEntry, &row)
	if ret != 0 {
		return windows.MibIpInterfaceRow{}, syscall.Errno(ret)
	}
	return row, nil
}

func disableWeakHostSend(row windows.MibIpInterfaceRow) error {
	current := windows.MibIpInterfaceRow{
		Family:         row.Family,
		InterfaceLuid:  row.InterfaceLuid,
		InterfaceIndex: row.InterfaceIndex,
	}
	ret := callIPInterfaceEntry(procGetIpInterfaceEntry, &current)
	if ret != 0 {
		return syscall.Errno(ret)
	}
	if current.WeakHostSend == 0 {
		return nil
	}
	// https://stackoverflow.com/questions/54857292/setipinterfaceentry-returns-error-invalid-parameter
	switch current.Family {
	case windows.AF_INET:
		if current.SitePrefixLength > 32 {
			current.SitePrefixLength = 0
		}
	case windows.AF_INET6:
		if current.SitePrefixLength > 128 {
			current.SitePrefixLength = 128
		}
	}
	current.WeakHostSend = 0
	ret = callIPInterfaceEntry(procSetIpInterfaceEntry, &current)
	if ret != 0 {
		return syscall.Errno(ret)
	}
	return nil
}

func interfaceFamilyName(family uint16) string {
	if family == windows.AF_INET {
		return "IPv4"
	}
	return "IPv6"
}
