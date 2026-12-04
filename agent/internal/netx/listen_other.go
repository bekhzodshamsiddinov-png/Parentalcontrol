//go:build !windows

package netx

import "net"

var ListenConfig = net.ListenConfig{}
