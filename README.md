# awdl

Native Apple Wireless Direct Link (AWDL) networking for Go.

`awdl` provides a lightweight transport layer for direct peer-to-peer communication between Apple devices using standard Go networking interfaces and native Darwin sockets.

- Pure Go — no cgo or Objective-C bindings.
- TCP and UDP over IPv6.
- Automatic link-local IPv6 zone handling.
- Compatible with the standard `net` package.
- Context-aware connection establishment.
- No dependencies beyond `golang.org/x/sys`.

## Overview

Apple Wireless Direct Link (AWDL) is a peer-to-peer wireless networking technology used by Apple services such as AirDrop and AirPlay.

AWDL allows compatible devices to communicate directly without requiring a shared wireless access point.

This package exposes the native `awdl0` interface through familiar Go networking primitives, allowing existing network protocols and applications to operate over AWDL without depending on Apple's Network framework.

## Installation

```sh
go get github.com/rtgnx/awdl
```

## Quick start

### TCP server

```go
package main

import (
    "context"
    "io"
    "log"
    "net"

    "github.com/rtgnx/awdl"
)

func main() {
    ln, err := awdl.Listen(
        context.Background(), "tcp", "[::]:7777",
    )
    if err != nil {
        log.Fatal(err)
    }
    defer ln.Close()

    for {
        conn, err := ln.Accept()
        if err != nil {
            log.Fatal(err)
        }

        go func(c net.Conn) {
            defer c.Close()
            io.Copy(c, c)
        }(conn)
    }
}
```

### TCP client

```go
conn, err := awdl.Dial("tcp", "[fe80::1234]:7777")
if err != nil {
    log.Fatal(err)
}
defer conn.Close()

fmt.Fprintln(conn, "Hello over AWDL")
```

Link-local IPv6 addresses are automatically scoped to the AWDL interface. Explicitly specifying `%awdl0` is optional.

### UDP

```go
conn, err := awdl.ListenPacket(
    context.Background(), "udp", "[::]:7777",
)
if err != nil {
    log.Fatal(err)
}
defer conn.Close()
```

The returned `net.PacketConn` can be used by existing UDP-based protocols, including QUIC implementations.

## Integration

The package exposes its socket configuration callback for integration with existing Go networking applications.

### Custom dialer

```go
dialer := net.Dialer{
    Control:   awdl.Control,
    Timeout:   5 * time.Second,
    KeepAlive: 30 * time.Second,
}
```

### Custom listener

```go
lc := net.ListenConfig{
    Control: awdl.Control,
}

ln, err := lc.Listen(
    context.Background(), "tcp6", "[::]:7777",
)
```

### HTTP client

```go
client := &http.Client{
    Transport: &http.Transport{
        DialContext: awdl.DialContext,
    },
}
```

## API

| Function | Description |
|---|---|
| `Listen` | Create a TCP listener. |
| `ListenPacket` | Create a UDP packet connection. |
| `Dial` | Establish a connection. |
| `DialContext` | Establish a context-aware connection. |
| `Control` | Configure a native socket for AWDL communication. |
| `Iface` | Retrieve the AWDL network interface. |
| `Available` | Check whether the interface exists. |
| `Addrs` | Retrieve local link-local IPv6 addresses. |

The package returns standard `net.Listener`, `net.Conn` and `net.PacketConn` interfaces.

## Supported networks

| Network | Supported |
|---|---|
| `tcp` | Yes, IPv6 only |
| `tcp6` | Yes |
| `udp` | Yes, IPv6 only |
| `udp6` | Yes |
| `tcp4` | No |
| `udp4` | No |

Generic network names are normalised to their IPv6 equivalents by the package's connection and listener functions.

When using `Control` directly, the underlying socket must be IPv6.

## Implementation

AWDL communication is enabled through two Darwin-specific socket options:

| Socket option | Purpose |
|---|---|
| `SO_RECV_ANYIF` | Enable reception through otherwise restricted interfaces. |
| `IPV6_BOUND_IF` | Bind an IPv6 socket to the AWDL interface. |

The interface index is resolved dynamically before socket configuration.


## Platform support

The native transport targets macOS on Apple Silicon and Intel architectures.

Other platforms are not supported by the native implementation. A fallback implementation allows cross-platform applications to import the package and detect unsupported environments at runtime.

```go
if !awdl.Available() {
    log.Fatal("AWDL interface unavailable")
}
```

Interface availability does not guarantee peer connectivity.


## Limitations

AWDL is managed by the operating system. This package configures sockets for AWDL communication but does not implement:

- Peer discovery.
- Interface activation or link maintenance.
- Peer authentication or encryption.
- Automatic transport selection or failover.
- The underlying AWDL wireless protocol.

Peer discovery and link activation may require an active system service or peer-to-peer Bonjour session.

Hostname resolution uses the standard Go resolver and is not necessarily restricted to AWDL. Literal IPv6 addresses are recommended when explicit interface selection is required.

The package relies on Darwin-specific socket behaviour that may change between macOS releases.

Applications requiring confidentiality or peer authentication should use an appropriate secure protocol.
