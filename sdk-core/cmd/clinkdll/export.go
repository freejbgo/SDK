//go:build clinkcompat

package main

/*
#include <stdint.h>
*/
import "C"

import sdkcore "shield/sdk-core"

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
