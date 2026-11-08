//go:build clinkcompat

package main

/*
#include <stdint.h>
#include <string.h>
*/
import "C"

import (
	"unsafe"

	sdkcore "shield/sdk-core"
)

func cString(p *C.char) string {
	if p == nil {
		return ""
	}
	return C.GoString(p)
}

//export clinkStart
func clinkStart(key *C.char) C.int {
	return C.int(sdkcore.ClinkInit(cString(key)))
}

//export clinkStop
func clinkStop() C.int {
	return C.int(sdkcore.Stop())
}

//export dunGetRunState
func dunGetRunState() C.int {
	return C.int(sdkcore.ClinkRunState())
}

//export dunSetAutoChangePort
func dunSetAutoChangePort(enabled C.int) {
	sdkcore.SetAutoChangeLocalPort(enabled != 0)
}

//export dunGetClientIP
func dunGetClientIP(conn C.uintptr_t) C.uint32_t {
	return C.uint32_t(sdkcore.ClientIP(uintptr(conn)))
}

//export dunGetClientIPv6
// Writes 16-byte player address (network order). Returns 16 on success, 0 if unknown.
// Pure IPv6 uses PROXY TCP6; IPv4 still available via dunGetClientIP.
func dunGetClientIPv6(conn C.uintptr_t, buf *C.uchar, buflen C.int) C.int {
	if buf == nil || buflen < 16 {
		return 0
	}
	var out [16]byte
	n := sdkcore.ClientIPv6(uintptr(conn), out[:])
	if n != 16 {
		return 0
	}
	C.memcpy(unsafe.Pointer(buf), unsafe.Pointer(&out[0]), C.size_t(16))
	return 16
}

//export dunGetCurrentTCPPort
func dunGetCurrentTCPPort(ip *C.char, port C.int) C.int {
	return C.int(sdkcore.ResolveListenPort(cString(ip), int(port)))
}

//export dunGetCurrentUDPPort
func dunGetCurrentUDPPort(ip *C.char, port C.int) C.int {
	return C.int(sdkcore.ResolveUDPListenPort(cString(ip), int(port)))
}

//export setPortConflictAlert
func setPortConflictAlert(_ C.int) {}
