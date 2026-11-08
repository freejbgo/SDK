package sdkcore

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

var (
	connPlayerIPv4        sync.Map // uintptr socket handle → uint32 (network byte order)
	connPlayerIPv4ByTuple sync.Map // "listenPort:clientPort" → uint32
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

func registerPlayerIPv4ForConn(c net.Conn, ipv4 uint32) {
	if ipv4 == 0 || c == nil {
		return
	}
	if h, ok := connSocketHandle(c); ok {
		connPlayerIPv4.Store(h, ipv4)
	}
	if key, ok := connTupleKey(c); ok {
		connPlayerIPv4ByTuple.Store(key, ipv4)
	}
}

func clearPlayerIPv4ForConn(c net.Conn) {
	if c == nil {
		return
	}
	if h, ok := connSocketHandle(c); ok {
		connPlayerIPv4.Delete(h)
	}
	if key, ok := connTupleKey(c); ok {
		connPlayerIPv4ByTuple.Delete(key)
	}
}

func clearAllPlayerIPv4() {
	connPlayerIPv4.Range(func(key, _ any) bool {
		connPlayerIPv4.Delete(key)
		return true
	})
	connPlayerIPv4ByTuple.Range(func(key, _ any) bool {
		connPlayerIPv4ByTuple.Delete(key)
		return true
	})
}

// peelNodeProxyV1 reads an optional PROXY v1 line from the node relay stream.
func peelNodeProxyV1(c net.Conn) (uint32, net.Conn) {
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	br := bufio.NewReader(c)
	line, err := br.ReadString('\n')
	_ = c.SetReadDeadline(time.Time{})
	if err != nil {
		if br.Buffered() > 0 {
			return 0, &readerConn{Conn: c, r: br}
		}
		return 0, c
	}
	trimmed := strings.TrimRight(line, "\r\n")
	if ip, ok := parseProxyV1TCP4Source(trimmed); ok {
		return ip, &readerConn{Conn: c, r: br}
	}
	restored := io.MultiReader(bytes.NewBufferString(line), br)
	return 0, &readerConn{Conn: c, r: restored}
}

func lookupPlayerIPv4(handle uintptr) uint32 {
	if v, ok := connPlayerIPv4.Load(handle); ok {
		if ip, ok := v.(uint32); ok && ip != 0 {
			return ip
		}
	}
	if key, ok := connTupleKeyFromHandle(handle); ok {
		if v, ok := connPlayerIPv4ByTuple.Load(key); ok {
			if ip, ok := v.(uint32); ok {
				return ip
			}
		}
	}
	return 0
}
