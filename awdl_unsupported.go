//go:build !darwin

package awdl

import (
	"context"
	"errors"
	"net"
	"syscall"
)

// Available reports whether the AWDL network interface is present.
//
// A return value of true does not imply that the interface is active,
// that peers have been discovered, or that connectivity is available.
func Available() bool {
	return false
}

// Iface returns the AWDL network interface.
// The returned interface reflects the current system configuration.
func Iface() (*net.Interface, error) {
	return nil, errors.ErrUnsupported
}

// Control configures an IPv6 TCP or UDP socket for AWDL communication.
//
// It enables reception of AWDL traffic and binds the socket to the
// AWDL network interface using Darwin-specific socket options.
//
// Control is suitable for use with net.Dialer.Control and
// net.ListenConfig.Control. It must be invoked before the socket
// is bound or connected.
//
// The network must be "tcp6" or "udp6". Other network types
// return an error matching ErrUnsupportedNetwork.
func Control(network, addr string, c syscall.RawConn) error {
	return errors.ErrUnsupported
}

// Listen announces on the AWDL network interface.
//
// The network must be "tcp" or "tcp6". The address follows the
// conventions of net.Listen, restricted to IPv6.
//
// Literal link-local IPv6 addresses without a zone are automatically
// scoped to the AWDL interface.
//
// The context controls listener creation but does not affect the
// returned listener after Listen succeeds.
func Listen(ctx context.Context, network, addr string) (net.Listener, error) {
	return nil, errors.ErrUnsupported
}

// ListenPacket announces on the AWDL network interface for
// connectionless communication.
//
// The network must be "udp" or "udp6". The address follows the
// conventions of net.ListenPacket, restricted to IPv6.
//
// Literal link-local IPv6 addresses without a zone are automatically
// scoped to the AWDL interface.
//
// The context controls socket creation but does not affect the
// returned packet connection after ListenPacket succeeds.
func ListenPacket(ctx context.Context, network, addr string) (net.PacketConn, error) {
	return nil, errors.ErrUnsupported
}

// Dial connects to the address on the AWDL network interface.
//
// The network must be "tcp", "tcp6", "udp", or "udp6".
// The address follows the conventions of net.Dial, restricted
// to IPv6.
//
// Literal link-local IPv6 addresses without a zone are automatically
// scoped to the AWDL interface.
//
// Dial uses context.Background internally. To specify a deadline
// or cancellation, use DialContext.
func Dial(network, addr string) (net.Conn, error) {
	return nil, errors.ErrUnsupported
}

// DialContext connects to the address on the AWDL network interface
// using the provided context.
//
// The network must be "tcp", "tcp6", "udp", or "udp6".
// The address follows the conventions of net.Dial, restricted
// to IPv6.
//
// Literal link-local IPv6 addresses without a zone are automatically
// scoped to the AWDL interface.
//
// If the context expires before the connection is established,
// DialContext returns an error. Once connected, expiration of the
// context does not affect the connection.
func DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	return nil, errors.ErrUnsupported
}
