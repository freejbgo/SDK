//go:build linux

package ingresspolicy

import (
	"fmt"
	"net/netip"
	"os/exec"
	"strconv"
	"strings"
)

const shieldComment = "shield-ingress"

const (
	denyNetV4    = "shield_ingress_deny_net4"
	denyNetV6    = "shield_ingress_deny_net6"
	denyRangeV4  = "shield_ingress_deny_range4"
	denyRangeV6  = "shield_ingress_deny_range6"
	allowNetV4   = "shield_ingress_allow_net4"
	allowNetV6   = "shield_ingress_allow_net6"
	allowRangeV4 = "shield_ingress_allow_range4"
	allowRangeV6 = "shield_ingress_allow_range6"
)

// syncPlatform applies node_ingress policy on INPUT (GOST listener ports for whitelist).
func syncPlatform(mode string, entries []string, ports []int) error {
	mode = strings.TrimSpace(mode)
	if mode == "" || mode == "open" {
		clearIPTablesRules("iptables")
		clearIPTablesRules("ip6tables")
		flushSets(denyNetV4, denyNetV6, denyRangeV4, denyRangeV6, allowNetV4, allowNetV6, allowRangeV4, allowRangeV6)
		return nil
	}
	nets4, nets6, ranges4, ranges6 := splitEntries(entries)
	switch mode {
	case "blacklist":
		clearIPTablesRules("iptables")
		clearIPTablesRules("ip6tables")
		flushSets(allowNetV4, allowNetV6, allowRangeV4, allowRangeV6)
		if len(entries) == 0 {
			flushSets(denyNetV4, denyNetV6, denyRangeV4, denyRangeV6)
			return nil
		}
		if err := syncNetSet(denyNetV4, "inet", nets4); err != nil {
			return err
		}
		if err := syncNetSet(denyNetV6, "inet6", nets6); err != nil {
			return err
		}
		if err := syncRangeSet(denyRangeV4, "inet", ranges4); err != nil {
			return err
		}
		if err := syncRangeSet(denyRangeV6, "inet6", ranges6); err != nil {
			return err
		}
		for _, spec := range []struct {
			ipt, set string
		}{
			{"iptables", denyNetV4}, {"ip6tables", denyNetV6},
			{"iptables", denyRangeV4}, {"ip6tables", denyRangeV6},
		} {
			if err := ensureGlobalDeny(spec.ipt, spec.set); err != nil {
				return err
			}
		}
		return nil
	case "whitelist":
		clearIPTablesRules("iptables")
		clearIPTablesRules("ip6tables")
		flushSets(denyNetV4, denyNetV6, denyRangeV4, denyRangeV6)
		if err := syncNetSet(allowNetV4, "inet", nets4); err != nil {
			return err
		}
		if err := syncNetSet(allowNetV6, "inet6", nets6); err != nil {
			return err
		}
		if err := syncRangeSet(allowRangeV4, "inet", ranges4); err != nil {
			return err
		}
		if err := syncRangeSet(allowRangeV6, "inet6", ranges6); err != nil {
			return err
		}
		if len(ports) == 0 {
			return nil
		}
		for _, p := range ports {
			if p < 1 || p > 65535 {
				continue
			}
			if err := ensureWhitelistPort("iptables", p, allowNetV4, allowRangeV4); err != nil {
				return err
			}
			if err := ensureWhitelistPort("ip6tables", p, allowNetV6, allowRangeV6); err != nil {
				return err
			}
		}
		return nil
	default:
		return flushAll()
	}
}

func splitEntries(entries []string) (nets4, nets6, ranges4, ranges6 []string) {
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
	return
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

func ensureGlobalDeny(ipt, setName string) error {
	args := []string{"-C", "INPUT", "-m", "set", "--match-set", setName, "src", "-m", "comment", "--comment", shieldComment, "-j", "DROP"}
	if err := run(ipt, args...); err != nil {
		insert := []string{"-I", "INPUT", "1", "-m", "set", "--match-set", setName, "src", "-m", "comment", "--comment", shieldComment, "-j", "DROP"}
		if err2 := run(ipt, insert...); err2 != nil {
			return fmt.Errorf("%s %s: %w", ipt, setName, err2)
		}
	}
	return nil
}

func ensureWhitelistPort(ipt string, port int, netSet, rangeSet string) error {
	ps := strconv.Itoa(port)
	acceptNet := []string{"-C", "INPUT", "-p", "tcp", "-m", "tcp", "--dport", ps, "-m", "set", "--match-set", netSet, "src", "-m", "comment", "--comment", shieldComment, "-j", "ACCEPT"}
	if run(ipt, acceptNet...) != nil {
		ins := []string{"-I", "INPUT", "1", "-p", "tcp", "-m", "tcp", "--dport", ps, "-m", "set", "--match-set", netSet, "src", "-m", "comment", "--comment", shieldComment, "-j", "ACCEPT"}
		if err := run(ipt, ins...); err != nil {
			return err
		}
	}
	acceptRange := []string{"-C", "INPUT", "-p", "tcp", "-m", "tcp", "--dport", ps, "-m", "set", "--match-set", rangeSet, "src", "-m", "comment", "--comment", shieldComment, "-j", "ACCEPT"}
	if run(ipt, acceptRange...) != nil {
		ins := []string{"-I", "INPUT", "1", "-p", "tcp", "-m", "tcp", "--dport", ps, "-m", "set", "--match-set", rangeSet, "src", "-m", "comment", "--comment", shieldComment, "-j", "ACCEPT"}
		if err := run(ipt, ins...); err != nil {
			return err
		}
	}
	drop := []string{"-C", "INPUT", "-p", "tcp", "-m", "tcp", "--dport", ps, "-m", "comment", "--comment", shieldComment, "-j", "DROP"}
	if run(ipt, drop...) != nil {
		ins := []string{"-I", "INPUT", "1", "-p", "tcp", "-m", "tcp", "--dport", ps, "-m", "comment", "--comment", shieldComment, "-j", "DROP"}
		if err := run(ipt, ins...); err != nil {
			return err
		}
	}
	return nil
}

func clearIPTablesRules(ipt string) {
	out, err := exec.Command(ipt, "-S", "INPUT").CombinedOutput()
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "-A INPUT ") || !strings.Contains(line, shieldComment) {
			continue
		}
		rule := strings.TrimSpace(strings.TrimPrefix(line, "-A INPUT "))
		if rule == "" {
			continue
		}
		args := append([]string{"-D", "INPUT"}, strings.Fields(rule)...)
		_ = run(ipt, args...)
	}
}

func flushSets(names ...string) {
	for _, name := range names {
		_ = run("ipset", "flush", name)
	}
}

func flushAll() error {
	clearIPTablesRules("iptables")
	clearIPTablesRules("ip6tables")
	flushSets(denyNetV4, denyNetV6, denyRangeV4, denyRangeV6, allowNetV4, allowNetV6, allowRangeV4, allowRangeV6)
	for i := 0; i < 128; i++ {
		sfx := groupSuffix(i)
		flushSets(
			denyNetV4+sfx, denyNetV6+sfx, denyRangeV4+sfx, denyRangeV6+sfx,
			allowNetV4+sfx, allowNetV6+sfx, allowRangeV4+sfx, allowRangeV6+sfx,
		)
	}
	return nil
}

func groupSuffix(i int) string {
	return "_g" + strconv.Itoa(i)
}

func syncPortPolicies(groups []PortPolicy) error {
	if err := flushAll(); err != nil {
		return err
	}
	for gi, g := range groups {
		if g.Mode == "" || g.Mode == "open" {
			continue
		}
		sfx := groupSuffix(gi)
		nets4, nets6, ranges4, ranges6 := splitEntries(g.Entries)
		switch g.Mode {
		case "blacklist":
			if len(g.Entries) == 0 {
				continue
			}
			d4, d6, dr4, dr6 := denyNetV4+sfx, denyNetV6+sfx, denyRangeV4+sfx, denyRangeV6+sfx
			if err := syncNetSet(d4, "inet", nets4); err != nil {
				return err
			}
			if err := syncNetSet(d6, "inet6", nets6); err != nil {
				return err
			}
			if err := syncRangeSet(dr4, "inet", ranges4); err != nil {
				return err
			}
			if err := syncRangeSet(dr6, "inet6", ranges6); err != nil {
				return err
			}
			for _, p := range g.Ports {
				if err := ensurePortDeny("iptables", p, d4, dr4); err != nil {
					return err
				}
				if err := ensurePortDeny("ip6tables", p, d6, dr6); err != nil {
					return err
				}
			}
		case "whitelist":
			a4, a6, ar4, ar6 := allowNetV4+sfx, allowNetV6+sfx, allowRangeV4+sfx, allowRangeV6+sfx
			if err := syncNetSet(a4, "inet", nets4); err != nil {
				return err
			}
			if err := syncNetSet(a6, "inet6", nets6); err != nil {
				return err
			}
			if err := syncRangeSet(ar4, "inet", ranges4); err != nil {
				return err
			}
			if err := syncRangeSet(ar6, "inet6", ranges6); err != nil {
				return err
			}
			for _, p := range g.Ports {
				if err := ensureWhitelistPort("iptables", p, a4, ar4); err != nil {
					return err
				}
				if err := ensureWhitelistPort("ip6tables", p, a6, ar6); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func ensurePortDeny(ipt string, port int, netSet, rangeSet string) error {
	if port < 1 || port > 65535 {
		return nil
	}
	ps := strconv.Itoa(port)
	for _, spec := range []struct {
		set string
	}{
		{netSet}, {rangeSet},
	} {
		if spec.set == "" {
			continue
		}
		chk := []string{"-C", "INPUT", "-p", "tcp", "-m", "tcp", "--dport", ps, "-m", "set", "--match-set", spec.set, "src", "-m", "comment", "--comment", shieldComment, "-j", "DROP"}
		if run(ipt, chk...) != nil {
			ins := []string{"-I", "INPUT", "1", "-p", "tcp", "-m", "tcp", "--dport", ps, "-m", "set", "--match-set", spec.set, "src", "-m", "comment", "--comment", shieldComment, "-j", "DROP"}
			if err := run(ipt, ins...); err != nil {
				return err
			}
		}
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