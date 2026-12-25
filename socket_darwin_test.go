//go:build darwin

package awdl

import (
	"context"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

func assertSocketOptions(t *testing.T, c syscall.Conn) {
	t.Helper()

	iface, err := Iface()
	if err != nil {
		t.Fatal(err)
	}

	raw, err := c.SyscallConn()
	if err != nil {
		t.Fatal(err)
	}

	var recvAnyIf, boundIf int
	var sockErr error

	err = raw.Control(func(fd uintptr) {
		recvAnyIf, sockErr = unix.GetsockoptInt(
			int(fd), unix.SOL_SOCKET, SO_RECV_ANYIF,
		)
		if sockErr != nil {
			return
		}

		boundIf, sockErr = unix.GetsockoptInt(
			int(fd), unix.IPPROTO_IPV6,
			unix.IPV6_BOUND_IF,
		)
	})

	if err != nil {
		t.Fatal(err)
	}
	if sockErr != nil {
		t.Fatal(sockErr)
	}

	if recvAnyIf != 1 {
		t.Errorf("SO_RECV_ANYIF = %d, want 1", recvAnyIf)
	}

	if boundIf != iface.Index {
		t.Errorf(
			"IPV6_BOUND_IF = %d, want %d",
			boundIf, iface.Index,
		)
	}
}

func TestTCPListen(t *testing.T) {
	if !Available() {
		t.Skip("AWDL unavailable")
	}

	ln, err := Listen(context.Background(), "tcp", "[::]:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	assertSocketOptions(t, ln.(syscall.Conn))
}

func TestUDPListen(t *testing.T) {
	if !Available() {
		t.Skip("AWDL unavailable")
	}

	pc, err := ListenPacket(
		context.Background(), "udp", "[::]:0",
	)
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()

	assertSocketOptions(t, pc.(syscall.Conn))
}

func TestInterface(t *testing.T) {
	if !Available() {
		t.Skip("AWDL unavailable")
	}

	iface, err := Iface()
	if err != nil {
		t.Fatal(err)
	}

	if iface.Name != AWDLInterface {
		t.Fatalf("unexpected interface: %s", iface.Name)
	}

	t.Logf(
		"interface=%s index=%d mtu=%d flags=%s",
		iface.Name, iface.Index, iface.MTU, iface.Flags,
	)
}
