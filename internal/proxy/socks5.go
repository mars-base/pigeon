package proxy

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
)

const (
	socks5Version = 0x05

	socksAuthNone     = 0x00
	socksAuthUserPass = 0x02
	socksAuthNoAccept = 0xff

	socksUserPassVersion = 0x01
	socksCmdConnect      = 0x01

	socksAddrIPv4   = 0x01
	socksAddrDomain = 0x03
	socksAddrIPv6   = 0x04
)

var socks5ReplyText = map[byte]string{
	0x01: "general SOCKS server failure",
	0x02: "connection not allowed by ruleset",
	0x03: "network unreachable",
	0x04: "host unreachable",
	0x05: "connection refused",
	0x06: "TTL expired",
	0x07: "command not supported",
	0x08: "address type not supported",
}

// socks5 runs the RFC 1928 negotiation and, when credentials are configured,
// the RFC 1929 username/password sub-negotiation.
func (d *Dialer) socks5(conn net.Conn, addr string) (net.Conn, error) {
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, d.fail("config", addr, fmt.Errorf("invalid target %q", addr))
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return nil, d.fail("config", addr, fmt.Errorf("invalid target port %q", portStr))
	}
	// RFC 1929 caps both fields at 255 bytes; a longer one can only fail later.
	if len(d.Config.Username) > 255 || len(d.Config.Password) > 255 {
		return nil, d.fail("config", addr, errors.New("username and password must be at most 255 bytes"))
	}
	if len(host) > 255 {
		return nil, d.fail("config", addr, errors.New("target host must be at most 255 bytes"))
	}

	auth := len(d.Config.Username) > 0 || len(d.Config.Password) > 0
	greeting := []byte{socks5Version, 1, socksAuthNone}
	if auth {
		greeting = []byte{socks5Version, 2, socksAuthNone, socksAuthUserPass}
	}
	if _, err := conn.Write(greeting); err != nil {
		return nil, d.fail("handshake", addr, err)
	}

	reply := make([]byte, 2)
	if _, err := io.ReadFull(conn, reply); err != nil {
		return nil, d.fail("handshake", addr, err)
	}
	if reply[0] != socks5Version {
		return nil, d.fail("handshake", addr, fmt.Errorf("unexpected SOCKS version %d", reply[0]))
	}
	switch reply[1] {
	case socksAuthNone:
		// The server picked no authentication; credentials stay unused.
	case socksAuthUserPass:
		if !auth {
			return nil, d.fail("auth", addr, errors.New("proxy requires a username and password"))
		}
		if err := socks5UserPass(conn, d.Config.Username, d.Config.Password); err != nil {
			return nil, d.fail("auth", addr, err)
		}
	case socksAuthNoAccept:
		return nil, d.fail("auth", addr, errors.New("proxy rejected every offered authentication method"))
	default:
		return nil, d.fail("auth", addr, fmt.Errorf("proxy chose unsupported authentication method %#x", reply[1]))
	}

	// Always send the FQDN (ATYP 0x03) so the proxy resolves the name. That
	// keeps DNS off the local machine; the caller asked for a proxy.
	req := []byte{socks5Version, socksCmdConnect, 0x00}
	if ip := net.ParseIP(host); ip != nil && ip.To4() != nil {
		req = append(req, socksAddrIPv4)
		req = append(req, ip.To4()...)
	} else if ip != nil {
		req = append(req, socksAddrIPv6)
		req = append(req, ip.To16()...)
	} else {
		req = append(req, socksAddrDomain, byte(len(host)))
		req = append(req, host...)
	}
	req = binary.BigEndian.AppendUint16(req, uint16(port))
	if _, err := conn.Write(req); err != nil {
		return nil, d.fail("handshake", addr, err)
	}

	head := make([]byte, 4)
	if _, err := io.ReadFull(conn, head); err != nil {
		return nil, d.fail("handshake", addr, err)
	}
	if head[0] != socks5Version {
		return nil, d.fail("handshake", addr, fmt.Errorf("unexpected SOCKS version %d", head[0]))
	}
	if head[1] != 0x00 {
		text, ok := socks5ReplyText[head[1]]
		if !ok {
			text = fmt.Sprintf("unknown reply code %#x", head[1])
		}
		return nil, d.fail("target", addr, errors.New(text))
	}

	// Drain the bound address so no stray bytes land in the caller's stream.
	var boundLen int
	switch head[3] {
	case socksAddrIPv4:
		boundLen = net.IPv4len
	case socksAddrIPv6:
		boundLen = net.IPv6len
	case socksAddrDomain:
		n := make([]byte, 1)
		if _, err := io.ReadFull(conn, n); err != nil {
			return nil, d.fail("handshake", addr, err)
		}
		boundLen = int(n[0])
	default:
		return nil, d.fail("handshake", addr, fmt.Errorf("unsupported address type %#x", head[3]))
	}
	if _, err := io.ReadFull(conn, make([]byte, boundLen+2)); err != nil {
		return nil, d.fail("handshake", addr, err)
	}
	return conn, nil
}

func socks5UserPass(conn net.Conn, user, pass string) error {
	req := []byte{socksUserPassVersion, byte(len(user))}
	req = append(req, user...)
	req = append(req, byte(len(pass)))
	req = append(req, pass...)
	if _, err := conn.Write(req); err != nil {
		return err
	}
	reply := make([]byte, 2)
	if _, err := io.ReadFull(conn, reply); err != nil {
		return err
	}
	if reply[0] != socksUserPassVersion {
		return fmt.Errorf("unexpected username/password sub-negotiation version %d", reply[0])
	}
	if reply[1] != 0x00 {
		return errors.New("proxy rejected the username or password")
	}
	return nil
}

func (d *Dialer) fail(stage, target string, err error) error {
	return &Error{Stage: stage, Proxy: d.Config.String(), Target: target, Err: err}
}
