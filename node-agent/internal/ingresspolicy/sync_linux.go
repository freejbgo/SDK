//go:build linux

package ingresspolicy

import (
	"fmt"
	"os/exec"
	"strings"
)

const ipSetName = "shield_ingress_deny"

// syncPlatform maintains a source IP deny set for node_ingress blacklist mode.
func syncPlatform(mode string, entries []string) error {
	if mode != "blacklist" || len(entries) == 0 {
		return flushOptional()
	}
	if err := run("ipset", "create", ipSetName, "hash:net", "family", "inet", "-exist"); err != nil {
		return err
	}
	if err := run("ipset", "flush", ipSetName); err != nil {
		return err
	}
	for _, cidr := range entries {
		if strings.TrimSpace(cidr) == "" {
			continue
		}
		if err := run("ipset", "add", ipSetName, cidr, "-exist"); err != nil {
			return err
		}
	}
	// Ensure DROP rule exists (idempotent check via -C).
	if err := run("iptables", "-C", "INPUT", "-m", "set", "--match-set", ipSetName, "src", "-j", "DROP"); err != nil {
		if err2 := run("iptables", "-I", "INPUT", "1", "-m", "set", "--match-set", ipSetName, "src", "-j", "DROP"); err2 != nil {
			return fmt.Errorf("iptables: %w", err2)
		}
	}
	return nil
}

func flushOptional() error {
	_ = run("ipset", "flush", ipSetName)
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