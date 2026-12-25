// Package awdl provides network primitives for Apple Wireless Direct
// Link (AWDL) using native Darwin sockets.
//
// The package supports TCP and UDP over IPv6 through the awdl0
// network interface. Its API follows the standard net package,
// allowing existing networking applications to communicate over AWDL
// without requiring cgo or Apple's Network framework.
//
// The generic network names "tcp" and "udp" are restricted to IPv6.
// Literal link-local IPv6 addresses are automatically scoped to the
// AWDL interface.
//
// Package awdl does not perform peer discovery, activate the AWDL
// interface, or maintain peer connectivity. These responsibilities
// are left to the caller and the operating system.
//
// On unsupported platforms, network operations return an error
// matching errors.ErrUnsupported.
package awdl

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
)

var (
	// AWDLInterface is the name of the AWDL network interface
	// on Darwin.
	AWDLInterface = "awdl0"

	// ErrUnsupportedNetwork indicates that the requested network
	// protocol or address family is not supported by this package.
	ErrUnsupportedNetwork = errors.New("awdl: unsupported network")
)

func normalizeNetwork(network string) (string, error) {
	switch network {
	case "tcp", "tcp6":
		return "tcp6", nil
	case "udp", "udp6":
		return "udp6", nil
	default:
		return "", fmt.Errorf("%w: %s", ErrUnsupportedNetwork, network)
	}
}

func normalizeAddr(addr string) (string, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", err
	}

	ip, err := netip.ParseAddr(host)
	if err != nil {
		// Hostname or wildcard.
		return addr, nil
	}

	if !ip.Is6() || ip.Is4In6() {
		return "", fmt.Errorf("awdl: IPv6 address required: %s", host)
	}

	if ip.Zone() != "" && ip.Zone() != AWDLInterface {
		return "", fmt.Errorf("awdl: invalid zone: %s", ip.Zone())
	}

	if ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		ip = ip.WithZone(AWDLInterface)
	}

	return net.JoinHostPort(ip.String(), port), nil
}

func normalize(network, addr string) (string, string, error) {
	n, err := normalizeNetwork(network)
	if err != nil {
		return "", "", err
	}

	a, err := normalizeAddr(addr)
	return n, a, err
}
