package nodedial

import (
	"fmt"
	"net/netip"

	"shield/control/internal/nodeaddr"
)


// ParsedAddressLists holds normalized dial and egress lists for node create.
type ParsedAddressLists struct {
	DialV4   []string
	DialV6   []string
	EgressV4 []string
	EgressV6 []string
}

// ParseCreate normalizes dial/egress arrays for POST /v1/operator/nodes.
func ParseCreate(dialAddrs, dialAddrs6, egressIps, egressIps6 []string) (ParsedAddressLists, error) {
	var out ParsedAddressLists
	if len(dialAddrs) == 0 {
		return out, fmt.Errorf("dialAddrs required")
	}
	if len(dialAddrs) > MaxDialV4 {
		return out, fmt.Errorf("%w: dialAddrs", ErrAddressLimit)
	}
	if len(dialAddrs6) > MaxDialV6 {
		return out, fmt.Errorf("%w: dialAddrs6", ErrAddressLimit)
	}
	if len(dialAddrs)+len(dialAddrs6) > MaxDialTotal {
		return out, fmt.Errorf("%w: total dial addresses", ErrAddressLimit)
	}
	if len(egressIps) != len(dialAddrs) {
		return out, fmt.Errorf("egressIps length must match dialAddrs")
	}
	if len(egressIps6) != len(dialAddrs6) {
		return out, fmt.Errorf("egressIps6 length must match dialAddrs6")
	}

	seen := map[string]struct{}{}
	hasV4Dial := false
	for _, raw := range dialAddrs {
		n, err := nodeaddr.Normalize(raw)
		if err != nil {
			return out, err
		}
		a, err := netip.ParseAddr(n)
		if err != nil || !a.Is4() {
			return out, fmt.Errorf("dialAddrs must be IPv4")
		}
		if _, ok := seen[n]; ok {
			return out, fmt.Errorf("duplicate dial address")
		}
		seen[n] = struct{}{}
		hasV4Dial = true
		out.DialV4 = append(out.DialV4, n)
	}
	if !hasV4Dial {
		return out, fmt.Errorf("at least one IPv4 dial address required")
	}
	for _, raw := range dialAddrs6 {
		n, err := nodeaddr.Normalize(raw)
		if err != nil {
			return out, err
		}
		a, err := netip.ParseAddr(n)
		if err != nil || !a.Is6() {
			return out, fmt.Errorf("dialAddrs6 must be IPv6")
		}
		if _, ok := seen[n]; ok {
			return out, fmt.Errorf("duplicate dial address")
		}
		seen[n] = struct{}{}
		out.DialV6 = append(out.DialV6, n)
	}
	for _, raw := range egressIps {
		n, err := nodeaddr.Normalize(raw)
		if err != nil {
			return out, err
		}
		out.EgressV4 = append(out.EgressV4, n)
	}
	for _, raw := range egressIps6 {
		n, err := nodeaddr.Normalize(raw)
		if err != nil {
			return out, err
		}
		out.EgressV6 = append(out.EgressV6, n)
	}
	return out, nil
}

// AllDialAddrs returns v4 then v6 dials in API order for session accessPoints.
func (p ParsedAddressLists) AllDialAddrs() []string {
	out := make([]string, 0, len(p.DialV4)+len(p.DialV6))
	out = append(out, p.DialV4...)
	out = append(out, p.DialV6...)
	return out
}