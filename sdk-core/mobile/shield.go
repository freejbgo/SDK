// Package mobile wraps sdkcore for gomobile Android and iOS builds.
package mobile

import sdkcore "shield/sdk-core"

// Shield exposes the shared engine to Android and iOS via gomobile.
type Shield struct{}

// Init starts or refreshes the SDK session.
func (Shield) Init(instance, key string) int {
	return sdkcore.Init(instance, key)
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
