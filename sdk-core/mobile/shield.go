// Package mobile wraps sdkcore for gomobile Android and iOS builds.
package mobile

import sdkcore "shield/sdk-core"

// Shield exposes the shared engine to Android and iOS via gomobile.
type Shield struct{}

// Init starts or refreshes the SDK session.
func (Shield) Init(instance, key string) int {
	return sdkcore.Init(instance, key)
}

// SetDeviceID sets optional bootstrap deviceId before Init (persisted per device when unset).
func (Shield) SetDeviceID(id string) bool {
	return sdkcore.SetDeviceID(id) == nil
}

// Stop shuts down listeners and active connections.
func (Shield) Stop() int {
	return sdkcore.Stop()
}

// State returns the engine state code.
func (Shield) State() int {
	return sdkcore.State()
}

// LocalPort returns the local listen port for rule index, or 0.
func (Shield) LocalPort(index int) int {
	return sdkcore.LocalPort(index)
}

// SetAutoChangeLocalPort enables local listen port auto-change before Init (dunSetAutoChangePort).
func (Shield) SetAutoChangeLocalPort(enabled bool) {
	sdkcore.SetAutoChangeLocalPort(enabled)
}

// ResolveListenPort maps configured TCP client port to actual loopback port (dunGetCurrentTCPPort).
func (Shield) ResolveListenPort(ip string, port int) int {
	return sdkcore.ResolveListenPort(ip, port)
}

// ResolveUDPListenPort maps configured UDP client port to actual loopback port (dunGetCurrentUDPPort).
func (Shield) ResolveUDPListenPort(ip string, port int) int {
	return sdkcore.ResolveUDPListenPort(ip, port)
}

// ClinkInit starts with compile-time InstanceID (clinkStart). Requires AAR/xcframework link -X InstanceID=….
func (Shield) ClinkInit(key string) int {
	return sdkcore.ClinkInit(key)
}
