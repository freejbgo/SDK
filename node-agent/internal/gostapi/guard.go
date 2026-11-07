package gostapi

import "sync/atomic"

var mutatingAllowed atomic.Bool

func init() {
	mutatingAllowed.Store(false)
}

// DisallowMutatingAPI blocks gost POST, PUT, and DELETE until AllowMutatingAPI.
func DisallowMutatingAPI() {
	mutatingAllowed.Store(false)
}

// AllowMutatingAPI permits gost POST, PUT, and DELETE after a successful heartbeat.
func AllowMutatingAPI() {
	mutatingAllowed.Store(true)
}

// MutatingAllowed reports whether alignment may call gost mutating APIs.
func MutatingAllowed() bool {
	return mutatingAllowed.Load()
}
