//go:build linux

package ingresspolicy

import (
	"fmt"
	"net/netip"
	"os/exec"
	"strings"
)

const (
	netSetV4    = "shield_ingress_deny_net4"
	netSetV6    = "shield_ingress_deny_net6"
	rangeSetV4  = "shield_ingress_deny_range4"
	rangeSetV6  = "shield_ingress_deny_range6"
)

// syncPlatform maintains source IP deny sets for node_ingress blacklist mode.
func syncPlatform(mode string, entries []string) error {
	if mode != "blacklist" || len(entries) == 0 {
		return flushAll()
	}
	var nets4, nets6, ranges4, ranges6 []string
	for _, raw := range entries {
		n, r6, r4, err := classifyEntry(raw)
		if err != nil {
			continue
		}
		if n != "" {
			p, _ := netip.ParsePrefix(n)
			if p.Addr().Is4() {
				nets4 = append(nets4, n)
			} else {
				nets6 = append(nets6, n)
			}
			continue
		}
		if r4 != "" {
			ranges4 = append(ranges4, r4)
		}
		if r6 != "" {
			ranges6 = append(ranges6, r6)
		}
	}
	if err := syncNetSet(netSetV4, "inet", nets4); err != nil {
		return err
	}
	if err := syncNetSet(netSetV6, "inet6", nets6); err != nil {
		return err
	}
	if err := syncRangeSet(rangeSetV4, "inet", ranges4); err != nil {
		return err
	}
	if err := syncRangeSet(rangeSetV6, "inet6", ranges6); err != nil {
		return err
	}
	for _, rule := range []struct {
		set string
	}{
		{netSetV4}, {netSetV6}, {rangeSetV4}, {rangeSetV6},
	} {
		if err := ensureDropRule(rule.set); err != nil {
			return err
		}
	}
	return nil
}

func classifyEntry(raw string) (prefix, rangeV4, rangeV6 string, err error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", "", "", fmt.Errorf("empty")
	}
	if strings.Contains(s, "/") {
		p, e := netip.ParsePrefix(s)
		if e != nil || !p.IsValid() {
			return "", "", "", e
		}
		return p.String(), "", "", nil
	}
	if i := strings.Index(s, "-"); i > 0 && strings.Count(s, "-") == 1 {
		start, e1 := netip.ParseAddr(s[:i])
		end, e2 := netip.ParseAddr(s[i+1:])
		if e1 != nil || e2 != nil || !start.IsValid() || !end.IsValid() || start.Is4() != end.Is4() {
			return "", "", "", fmt.Errorf("bad range")
		}
		canon := start.String() + "-" + end.String()
		if start.Is4() {
			return "", canon, "", nil
		}
		return "", "", canon, nil
	}
	a, e := netip.ParseAddr(s)
	if e != nil || !a.IsValid() {
		return "", "", "", e
	}
	bits := 32
	if a.Is6() {
		bits = 128
	}
	return netip.PrefixFrom(a.Unmap(), bits).String(), "", "", nil
}

func syncNetSet(name, family string, entries []string) error {
	if len(entries) == 0 {
		_ = run("ipset", "flush", name)
		return nil
	}
	if err := run("ipset", "create", name, "hash:net", "family", family, "-exist"); err != nil {
		return err
	}
	if err := run("ipset", "flush", name); err != nil {
		return err
	}
	for _, e := range entries {
		if err := run("ipset", "add", name, e, "-exist"); err != nil {
			return err
		}
	}
	return nil
}

func syncRangeSet(name, family string, entries []string) error {
	if len(entries) == 0 {
		_ = run("ipset", "flush", name)
		return nil
	}
	if err := run("ipset", "create", name, "hash:ip,range", "family", family, "-exist"); err != nil {
		return err
	}
	if err := run("ipset", "flush", name); err != nil {
		return err
	}
	for _, e := range entries {
		if err := run("ipset", "add", name, e, "-exist"); err != nil {
			return err
		}
	}
	return nil
}

func ensureDropRule(setName string) error {
	if err := run("iptables", "-C", "INPUT", "-m", "set", "--match-set", setName, "src", "-j", "DROP"); err != nil {
		if err2 := run("iptables", "-I", "INPUT", "1", "-m", "set", "--match-set", setName, "src", "-j", "DROP"); err2 != nil {
			return fmt.Errorf("iptables %s: %w", setName, err2)
		}
	}
	return nil
}

func flushAll() error {
	for _, name := range []string{netSetV4, netSetV6, rangeSetV4, rangeSetV6} {
		_ = run("ipset", "flush", name)
	}
	return nil
}

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %w (%s)", name, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}