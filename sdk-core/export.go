//go:build linux

package sdkcore

/*
#cgo CFLAGS: -I${SRCDIR}
int shield_export_p837_run(void);
*/
import "C"
import "testing"

func init() {
	if !testing.Testing() {
		return
	}
	if got := int(C.shield_export_p837_run()); got != 0 {
		panic("export_test.c shield_export_p837_run failed")
	}
}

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