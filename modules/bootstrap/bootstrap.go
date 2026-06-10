// Copyright 2020 Adguard Software Ltd
// Copyright 2026 OpenKaze
// Licensed under the Apache License, Version 2.0 (the "License");

// Package bootstrap provides types and functions to resolve upstream hostnames
// and to dial retrieved addresses.
package bootstrap

import (
	"context"
	"net"
)

// Network is a network type for use in [Resolver]'s methods.
type Network = string

const (
	// NetworkIP is a network type for both address families.
	NetworkIP Network = "ip"

	// NetworkIP4 is a network type for IPv4 address family.
	NetworkIP4 Network = "ip4"

	// NetworkIP6 is a network type for IPv6 address family.
	NetworkIP6 Network = "ip6"

	// NetworkTCP is a network type for TCP connections.
	NetworkTCP Network = "tcp"

	// NetworkUDP is a network type for UDP connections.
	NetworkUDP Network = "udp"
)

// DialHandler creates a raw TCP/UDP connection to the upstream server.
//
// TODO:注释不清晰
//
// The upstream destination is fixed when the handler is constructed,
// so addr is ignored.
//
// This function ONLY performs socket-level connection.
// TLS / DNS / protocol logic is handled by upper layers.
//
// network MUST be one of [NetworkTCP] or [NetworkUDP].
type DialHandler func(ctx context.Context, network Network, addr string) (conn net.Conn, err error)
