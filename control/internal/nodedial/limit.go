package nodedial

import "errors"

// Address list limits for POST/PATCH operator nodes.
const (
	MaxDialV4    = 256
	MaxDialV6    = 256
	MaxDialTotal = 512
)

// ErrAddressLimit is returned when dialAddrs / dialAddrs6 counts exceed MaxDial*.
var ErrAddressLimit = errors.New("address limit exceeded")