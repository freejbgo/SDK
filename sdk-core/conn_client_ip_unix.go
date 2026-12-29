//go:build !windows

package sdkcore

import (
	"net"
	"syscall"
)

func socketNamePair(handle uintptr) (local, remote net.Addr, ok bool) {
	sa, err := syscall.Getsockname(int(handle))
	if err != nil {
		return nil, nil, false
	}
	ra, err := syscall.Getpeername(int(handle))
	if err != nil {
		return nil, nil, false
	}
	la, ok1 := syscallAddrToNet(sa)
	rb, ok2 := syscallAddrToNet(ra)
	if !ok1 || !ok2 {
		return nil, nil, false
	}
	return la, rb, true
}