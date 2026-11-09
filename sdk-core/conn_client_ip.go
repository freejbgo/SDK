package sdkcore

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

var (
	connPlayerAddr        sync.Map // uintptr socket handle → netip.Addr
	connPlayerAddrByTuple sync.Map // "listenPort:clientPort" → netip.Addr
)

type readerConn struct {
	net.Conn
	r io.Reader
}

func (c *readerConn) Read(p []byte) (int, error) {
	return c.r.Read(p)
}

func relayTupleKey(listenPort, clientPort int) string {
	return fmt.Sprintf("%d:%d", listenPort, clientPort)
}

func connTupleKey(c net.Conn) (string, bool) {
	lh, lp, okL := hostPortInt(c.LocalAddr())
	rh, rp, okR := hostPortInt(c.RemoteAddr())
	if !okL || !okR || !isLoopbackHost(lh) || !isLoopbackHost(rh) {
		return "", false
	}
	mu.Lock()
	ports := append([]int(nil), ruleLocalPorts...)
	mu.Unlock()
	for _, listen := range ports {
		if lp == listen {
			return relayTupleKey(listen, rp), true
		}
		if rp == listen {
			return relayTupleKey(listen, lp), true
		}
	}
	return "", false
}

func connTupleKeyFromHandle(handle uintptr) (string, bool) {
	la, ra, ok := socketNamePair(handle)
	if !ok {
		return "", false
	}
	return connTupleKey(&staticAddrsConn{local: la, remote: ra})
}

type staticAddrsConn struct {
	local, remote net.Addr
}

func (s *staticAddrsConn) Read([]byte) (int, error)  { return 0, fmt.Errorf("staticAddrsConn") }
func (s *staticAddrsConn) Write([]byte) (int, error) { return 0, fmt.Errorf("staticAddrsConn") }
func (s *staticAddrsConn) Close() error              { return nil }
func (s *staticAddrsConn) LocalAddr() net.Addr       { return s.local }
func (s *staticAddrsConn) RemoteAddr() net.Addr      { return s.remote }
func (s *staticAddrsConn) SetDeadline(time.Time) error      { return nil }
func (s *staticAddrsConn) SetReadDeadline(time.Time) error  { return nil }
func (s *staticAddrsConn) SetWriteDeadline(time.Time) error { return nil }

func hostPortInt(addr net.Addr) (host string, port int, ok bool) {
	if addr == nil {
		return "", 0, false
	}
	h, ps, err := net.SplitHostPort(addr.String())
	if err != nil {
		return "", 0, false
	}
	p, err := strconv.Atoi(ps)
	if err != nil {
		return "", 0, false
	}
	return h, p, true
}

func isLoopbackHost(host string) bool {
	host = strings.TrimPrefix(host, "[")
	host = strings.TrimSuffix(host, "]")
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func socketNamePair(handle uintptr) (local, remote net.Addr, ok bool) {
	sa, err := syscall.Getsockname(int(handle))
	if err != nil {
		return nil, nil, false
	}
	ra, err := syscall.Getpeername(int(handle))
	if err != nil {
		return nil, nil, false
	}
	la, ok1 := syscallAddrToNet(sa)
	rb, ok2 := syscallAddrToNet(ra)
	if !ok1 || !ok2 {
		return nil, nil, false
	}
	return la, rb, true
}

func syscallAddrToNet(sa syscall.Sockaddr) (net.Addr, bool) {
	switch a := sa.(type) {
	case *syscall.SockaddrInet4:
		return &net.TCPAddr{IP: net.IPv4(a.Addr[0], a.Addr[1], a.Addr[2], a.Addr[3]), Port: a.Port}, true
	case *syscall.SockaddrInet6:
		ip := make(net.IP, net.IPv6len)
		copy(ip, a.Addr[:])
		return &net.TCPAddr{IP: ip, Port: a.Port}, true
	default:
		return nil, false
	}
}

func connSocketHandle(c net.Conn) (uintptr, bool) {
	if tc, ok := c.(interface{ NetConn() net.Conn }); ok {
		if inner := tc.NetConn(); inner != nil {
			c = inner
		}
	}
	sc, ok := c.(syscall.Conn)
	if !ok {
		return 0, false
	}
	rc, err := sc.SyscallConn()
	if err != nil {
		return 0, false
	}
	var handle uintptr
	err = rc.Control(func(fd uintptr) {
		handle = fd
	})
	if err != nil || handle == 0 {
		return 0, false
	}
	return handle, true
}

func registerPlayerAddrForConn(c net.Conn, addr netip.Addr) {
	if !addr.IsValid() || c == nil {
		return
	}
	if h, ok := connSocketHandle(c); ok {
		connPlayerAddr.Store(h, addr)
	}
	if key, ok := connTupleKey(c); ok {
		connPlayerAddrByTuple.Store(key, addr)
	}
}

func clearPlayerAddrForConn(c net.Conn) {
	if c == nil {
		return
	}
	if h, ok := connSocketHandle(c); ok {
		connPlayerAddr.Delete(h)
	}
	if key, ok := connTupleKey(c); ok {
		connPlayerAddrByTuple.Delete(key)
	}
}

func clearAllPlayerAddr() {
	connPlayerAddr.Range(func(key, _ any) bool {
		connPlayerAddr.Delete(key)
		return true
	})
	connPlayerAddrByTuple.Range(func(key, _ any) bool {
		connPlayerAddrByTuple.Delete(key)
		return true
	})
}

const maxProxyV1LineBytes = 512

// peelNodeProxyV1 reads an optional PROXY v1 line from the node relay stream.
func peelNodeProxyV1(c net.Conn) (netip.Addr, net.Conn) {
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	lr := &io.LimitedReader{R: c, N: maxProxyV1LineBytes + 1}
	br := bufio.NewReader(lr)
	line, err := br.ReadString('\n')
	_ = c.SetReadDeadline(time.Time{})
	if err != nil && lr.N == 0 {
		_ = c.Close()
		return netip.Addr{}, c
	}
	if err != nil {
		if br.Buffered() > 0 {
			return netip.Addr{}, &readerConn{Conn: c, r: br}
		}
		return netip.Addr{}, c
	}
	trimmed := strings.TrimRight(line, "\r\n")
	if addr, ok := parseProxyV1ClientAddr(trimmed); ok {
		return addr, &readerConn{Conn: c, r: br}
	}
	restored := io.MultiReader(bytes.NewBufferString(line), br)
	return netip.Addr{}, &readerConn{Conn: c, r: restored}
}

func lookupPlayerAddr(handle uintptr) (netip.Addr, bool) {
	if v, ok := connPlayerAddr.Load(handle); ok {
		if addr, ok := v.(netip.Addr); ok && addr.IsValid() {
			return addr, true
		}
	}
	if key, ok := connTupleKeyFromHandle(handle); ok {
		if v, ok := connPlayerAddrByTuple.Load(key); ok {
			if addr, ok := v.(netip.Addr); ok && addr.IsValid() {
				return addr, true
			}
		}
	}
	return netip.Addr{}, false
}

func lookupPlayerIPv4(handle uintptr) uint32 {
	addr, ok := lookupPlayerAddr(handle)
	if !ok {
		return 0
	}
	if addr.Is4() || addr.Is4In6() {
		v4 := addr.As4()
		return binary.BigEndian.Uint32(v4[:])
	}
	return 0
}
