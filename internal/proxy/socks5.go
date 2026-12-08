package proxy

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/url"
	"strconv"
	"time"
)

func dialSOCKS5(ctx context.Context, proxyAddr string, auth *url.Userinfo, network, addr string) (net.Conn, error) {
	if network != "tcp" && network != "tcp4" && network != "tcp6" {
		return nil, fmt.Errorf("SOCKS5 supports TCP only, got %s", network)
	}
	dialer := &net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", proxyAddr)
	if err != nil {
		return nil, err
	}
	if deadline, ok := ctx.Deadline(); ok {
		conn.SetDeadline(deadline)
	}
	fail := func(err error) (net.Conn, error) {
		conn.Close()
		return nil, err
	}
	methods := []byte{0x00}
	if auth != nil {
		methods = []byte{0x00, 0x02}
	}
	greeting := append([]byte{0x05, byte(len(methods))}, methods...)
	if _, err := conn.Write(greeting); err != nil {
		return fail(err)
	}
	reply := make([]byte, 2)
	if _, err := io.ReadFull(conn, reply); err != nil {
		return fail(err)
	}
	if reply[0] != 0x05 {
		return fail(fmt.Errorf("SOCKS5: unexpected version %d", reply[0]))
	}
	switch reply[1] {
	case 0x00:
	case 0x02:
		if auth == nil {
			return fail(fmt.Errorf("SOCKS5: proxy requires authentication"))
		}
		user := auth.Username()
		pass, _ := auth.Password()
		if len(user) > 255 || len(pass) > 255 {
			return fail(fmt.Errorf("SOCKS5: credentials are too long"))
		}
		request := []byte{0x01, byte(len(user))}
		request = append(request, user...)
		request = append(request, byte(len(pass)))
		request = append(request, pass...)
		if _, err := conn.Write(request); err != nil {
			return fail(err)
		}
		if _, err := io.ReadFull(conn, reply); err != nil {
			return fail(err)
		}
		if reply[1] != 0x00 {
			return fail(fmt.Errorf("SOCKS5: authentication failed"))
		}
	default:
		return fail(fmt.Errorf("SOCKS5: no acceptable authentication method"))
	}
	host, portText, err := net.SplitHostPort(addr)
	if err != nil {
		return fail(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return fail(fmt.Errorf("SOCKS5: invalid port %q", portText))
	}
	request := []byte{0x05, 0x01, 0x00}
	if ip := net.ParseIP(host); ip != nil {
		if ip4 := ip.To4(); ip4 != nil {
			request = append(request, 0x01)
			request = append(request, ip4...)
		} else {
			request = append(request, 0x04)
			request = append(request, ip.To16()...)
		}
	} else {
		if len(host) > 255 {
			return fail(fmt.Errorf("SOCKS5: hostname is too long"))
		}
		request = append(request, 0x03, byte(len(host)))
		request = append(request, host...)
	}
	request = binary.BigEndian.AppendUint16(request, uint16(port))
	if _, err := conn.Write(request); err != nil {
		return fail(err)
	}
	header := make([]byte, 4)
	if _, err := io.ReadFull(conn, header); err != nil {
		return fail(err)
	}
	if header[0] != 0x05 {
		return fail(fmt.Errorf("SOCKS5: unexpected version %d", header[0]))
	}
	if header[1] != 0x00 {
		return fail(fmt.Errorf("SOCKS5: connect failed with code %d", header[1]))
	}
	switch header[3] {
	case 0x01:
		if _, err := io.ReadFull(conn, make([]byte, 6)); err != nil {
			return fail(err)
		}
	case 0x04:
		if _, err := io.ReadFull(conn, make([]byte, 18)); err != nil {
			return fail(err)
		}
	case 0x03:
		length := make([]byte, 1)
		if _, err := io.ReadFull(conn, length); err != nil {
			return fail(err)
		}
		if _, err := io.ReadFull(conn, make([]byte, int(length[0])+2)); err != nil {
			return fail(err)
		}
	default:
		return fail(fmt.Errorf("SOCKS5: unknown address type %d", header[3]))
	}
	conn.SetDeadline(time.Time{})
	return conn, nil
}
