//go:build !windows

package dnsserver

import "net"

var listenConfig = net.ListenConfig{}
