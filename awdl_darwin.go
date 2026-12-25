package awdl

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"syscall"

	"golang.org/x/sys/unix"
)

const (
	// SO_RECV_ANYIF enables reception of packets arriving through
	// otherwise restricted network interfaces.
	SO_RECV_ANYIF = 0x1104
)

var (
	listenConfig  = net.ListenConfig{Control: Control}
	DefaultDialer = net.Dialer{Control: Control}
)

// Iface returns the AWDL network interface.
// The returned interface reflects the current system configuration.
func Iface() (*net.Interface, error) {
	return net.InterfaceByName(AWDLInterface)
}

// Available reports whether the AWDL network interface is present.
//
// A return value of true does not imply that the interface is active,
// that peers have been discovered, or that connectivity is available.
func Available() bool {
	_, err := Iface()
	return err == nil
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
	switch network {
	case "tcp6", "udp6":
		break
	default:
		return fmt.Errorf("%w %q", ErrUnsupportedNetwork, network)
	}

	iface, err := Iface()

	if err != nil {
		return err
	}

	var serr error

	err = c.Control(func(fd uintptr) {
		serr = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, SO_RECV_ANYIF, 1)
		if serr != nil {
			serr = fmt.Errorf("awdl: SO_RECV_ANYIF: %w", serr)
			return
		}

		serr = unix.SetsockoptInt(
			int(fd), unix.IPPROTO_IPV6, unix.IPV6_BOUND_IF, iface.Index,
		)

		if serr != nil {
			serr = fmt.Errorf("awdl: IPV6_BOUND_IF: %w", serr)
		}
	})

	if err != nil {
		return err
	}

	return serr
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
	network, addr, err := normalize(network, addr)
	if err != nil {
		return nil, err
	}
	return listenConfig.Listen(ctx, network, addr)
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
	network, addr, err := normalize(network, addr)
	if err != nil {
		return nil, err
	}
	return listenConfig.ListenPacket(ctx, network, addr)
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
	network, addr, err := normalize(network, addr)
	if err != nil {
		return nil, err
	}
	return DefaultDialer.Dial(network, addr)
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
	network, addr, err := normalize(network, addr)
	if err != nil {
		return nil, err
	}
	return DefaultDialer.DialContext(ctx, network, addr)
}

// Addrs returns the IPv6 link-local unicast addresses assigned to
// the AWDL network interface.
//
// Each returned address includes the AWDL interface zone.
// If no link-local addresses are assigned, Addrs returns an empty
// slice and a nil error.
func Addrs() ([]netip.Addr, error) {
	iface, err := Iface()
	if err != nil {
		return nil, err
	}

	addrs, err := iface.Addrs()
	if err != nil {
		return nil, err
	}

	var result []netip.Addr

	for _, addr := range addrs {
		prefix, err := netip.ParsePrefix(addr.String())
		if err != nil {
			continue
		}

		ip := prefix.Addr()

		if ip.Is6() && ip.IsLinkLocalUnicast() {
			result = append(result, ip.WithZone(AWDLInterface))
		}
	}

	return result, nil
}
