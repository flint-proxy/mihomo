//go:build !windows

package sing_tun

import "time"

func checkPlatformInterfaceOptions(tunName string, interfaceName string, interfaceIndex int) time.Duration {
	return 0
}
