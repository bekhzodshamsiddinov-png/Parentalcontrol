//go:build windows

package dnsserver

import (
	"net"
	"syscall"

	"golang.org/x/sys/windows"
)

// SO_EXCLUSIVEADDRUSE — boshqa jarayon (masalan, bola) xuddi shu portni "o'g'irlab" bog'lay olmaydi.
var listenConfig = net.ListenConfig{Control: func(_, _ string, c syscall.RawConn) error {
	var serr error
	err := c.Control(func(fd uintptr) {
		serr = windows.SetsockoptInt(windows.Handle(fd), windows.SOL_SOCKET, ^4, 1) // SO_EXCLUSIVEADDRUSE = ~SO_REUSEADDR
	})
	if err != nil {
		return err
	}
	return serr
}}
