//go:build linux && cgo && !shielddll && !clinkcompat

package sdkcore

/*
#include <stdint.h>
*/
import "C"

func cString(p *C.char) string {
	if p == nil {
		return ""
	}
	return C.GoString(p)
}

//export Shield_Init
func Shield_Init(instance *C.char, key *C.char) C.int {
	return C.int(Init(cString(instance), cString(key)))
}

//export Shield_Stop
func Shield_Stop() C.int {
	return C.int(Stop())
}

//export Shield_State
func Shield_State() C.int {
	return C.int(State())
}

//export Shield_LocalPort
func Shield_LocalPort(index C.int) C.int {
	return C.int(LocalPort(int(index)))
}
