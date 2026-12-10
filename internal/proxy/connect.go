package proxy

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
)

// httpConnect issues an HTTP CONNECT tunnel request and returns the tunnelled
// connection once the proxy answers 200.
func (d *Dialer) httpConnect(conn net.Conn, addr string) (net.Conn, error) {
	if _, portStr, err := net.SplitHostPort(addr); err != nil {
		return nil, d.fail("config", addr, fmt.Errorf("invalid target %q", addr))
	} else if port, err := strconv.Atoi(portStr); err != nil || port < 1 || port > 65535 {
		return nil, d.fail("config", addr, fmt.Errorf("invalid target port %q", portStr))
	}

	var req strings.Builder
	req.WriteString("CONNECT ")
	req.WriteString(addr)
	req.WriteString(" HTTP/1.1\r\nHost: ")
	req.WriteString(addr)
	req.WriteString("\r\n")
	if d.Config.Username != "" || d.Config.Password != "" {
		creds := d.Config.Username + ":" + d.Config.Password
		req.WriteString("Proxy-Authorization: Basic ")
		req.WriteString(base64.StdEncoding.EncodeToString([]byte(creds)))
		req.WriteString("\r\n")
	}
	req.WriteString("\r\n")
	if _, err := conn.Write([]byte(req.String())); err != nil {
		return nil, d.fail("handshake", addr, err)
	}

	br := bufio.NewReader(conn)
	// Only the status line is used. Some proxies echo the request, credentials
	// included, in an error body, so the body is never read into an error.
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodConnect})
	if err != nil {
		return nil, d.fail("handshake", addr, err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		stage := "handshake"
		if resp.StatusCode == http.StatusProxyAuthRequired || resp.StatusCode == http.StatusForbidden {
			stage = "auth"
		}
		// resp.Status is the status line as sent ("407 Proxy Authentication
		// Required") and never includes a body.
		return nil, d.fail(stage, addr, fmt.Errorf("proxy answered %s", resp.Status))
	}

	// bufio may have read past the response into the tunnelled stream; those
	// bytes must reach the caller before the raw connection does.
	if n := br.Buffered(); n > 0 {
		buffered := make([]byte, n)
		if _, err := io.ReadFull(br, buffered); err != nil {
			return nil, d.fail("handshake", addr, err)
		}
		return &bufferedConn{Conn: conn, reader: io.MultiReader(bytes.NewReader(buffered), conn)}, nil
	}
	return conn, nil
}

// bufferedConn drains bytes already read out of the connection before reading
// from the connection itself.
type bufferedConn struct {
	net.Conn
	reader io.Reader
}

func (c *bufferedConn) Read(p []byte) (int, error) { return c.reader.Read(p) }
