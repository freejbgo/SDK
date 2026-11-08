//go:build linux && cgo && !shielddll && !clinkcompat

package sdkcore

/*
#cgo CFLAGS: -I${SRCDIR}/exporttest
#include "p837_test.c"
*/
import "C"
import "testing"

func init() {
	if !testing.Testing() {
		return
	}
	if got := int(C.shield_export_p837_run()); got != 0 {
		panic("exporttest/p837_test.c shield_export_p837_run failed")
	}
}
