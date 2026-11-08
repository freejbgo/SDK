package sdkcore

import (
	"context"
	"net"
	"sort"
	"strconv"
	"strings"
	"time"
)

// tunnelUdpDialContext is production nil; tests may redirect node UDP dials.
var tunnelUdpDialContext func(ctx context.Context, network, addr string) (net.Conn, error)

var (
	udpListeners           []*net.UDPConn
	ruleLocalUdpPorts      []int
	configuredUdpPortRemap map[int]int
)

func closeUdpListeners() {
	for _, pc := range udpListeners {
		_ = pc.Close()
	}
	udpListeners = nil
	ruleLocalUdpPorts = nil
	configuredUdpPortRemap = nil
	if tunnelSnap != nil {
		tunnelSnap.rulesByLocalUdp = nil
	}
}

func bindLocalUdpPorts(rules []bootstrapRule, tunnelReady bool) (bool, map[int]bootstrapRule) {
	closeUdpListeners()
	if !tunnelReady {
		return true, nil
	}
	sorted := append([]bootstrapRule(nil), rules...)
	sort.Slice(sorted, func(i, j int) bool {
		return strings.Compare(sorted[i].ID, sorted[j].ID) > 0
	})
	ports := make([]int, 0, len(sorted))
	opened := make([]*net.UDPConn, 0, len(sorted))
	rulesByLocal := make(map[int]bootstrapRule, len(sorted))
	for _, rule := range sorted {
		configured := rule.LocalUdpPort
		if configured <= 0 {
			continue
		}
		nodeUdp := rule.NodeUdpPort
		if nodeUdp <= 0 {
			nodeUdp = rule.NodePort
		}
		rule.NodeUdpPort = nodeUdp
		lp := configured
		pc, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: lp})
		if err != nil {
			if !AutoChangeLocalPort() {
				closeUdpListeners()
				return false, nil
			}
			pc, err = net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
			if err != nil {
				closeUdpListeners()
				return false, nil
			}
			lp = pc.LocalAddr().(*net.UDPAddr).Port
			if configuredUdpPortRemap == nil {
				configuredUdpPortRemap = make(map[int]int, len(sorted))
			}
			configuredUdpPortRemap[configured] = lp
		}
		rulesByLocal[lp] = rule
		go relayUdpListener(pc, lp)
		opened = append(opened, pc)
		ports = append(ports, lp)
	}
	udpListeners = opened
	ruleLocalUdpPorts = ports
	return true, rulesByLocal
}

func relayUdpListener(pc *net.UDPConn, localUdpPort int) {
	buf := make([]byte, 65507)
	for {
		n, client, err := pc.ReadFromUDP(buf)
		if err != nil {
			return
		}
		payload := append([]byte(nil), buf[:n]...)
		go forwardUdpDatagram(pc, localUdpPort, client, payload)
	}
}

func forwardUdpDatagram(pc *net.UDPConn, localUdpPort int, client *net.UDPAddr, payload []byte) {
	mu.Lock()
	snap := tunnelSnap
	if snap == nil || snap.rulesByLocalUdp == nil {
		mu.Unlock()
		return
	}
	rule, ok := snap.rulesByLocalUdp[localUdpPort]
	ap := snap.accessPoint
	mu.Unlock()
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	remote, err := dialNodeUDP(ctx, snap, ap, rule.NodeUdpPort)
	if err != nil {
		return
	}
	defer remote.Close()
	if _, err := remote.Write(payload); err != nil {
		return
	}
	_ = remote.SetReadDeadline(time.Now().Add(2 * time.Second))
	resp := make([]byte, len(payload)+256)
	n, err := remote.Read(resp)
	if err != nil || n == 0 {
		return
	}
	_, _ = pc.WriteToUDP(resp[:n], client)
}

func dialNodeUDP(ctx context.Context, snap *tunnelSnapshot, ap bootstrapAccessPoint, nodePort int) (net.Conn, error) {
	addr := net.JoinHostPort(ap.DialAddr, strconv.Itoa(nodePort))
	testHookMu.RLock()
	dial := tunnelUdpDialContext
	testHookMu.RUnlock()
	if dial != nil {
		return dial(ctx, "udp", addr)
	}
	d := &net.Dialer{}
	return d.DialContext(ctx, "udp", addr)
}
