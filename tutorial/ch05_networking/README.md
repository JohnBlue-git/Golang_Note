# Chapter 05 — Networking and Inter-Process Communication

Go's `net` package provides portable stream and datagram APIs. A socket is a
byte stream, not a message queue: one `Write` is not guaranteed to correspond
to one `Read`, so real protocols need framing, length prefixes, delimiters, or
another message boundary.

## TCP echo baseline

[`main.go`](main.go) binds an ephemeral loopback TCP port, accepts one
connection, echoes bytes, and half-closes the client's write side so the
server can observe EOF. [`main_test.go`](main_test.go) exercises the same
contract. Production servers also need deadlines, input limits, connection
lifetimes, and graceful shutdown.

| C++ | Go | Note |
|---|---|---|
| POSIX `socket`/`bind`/`listen`/`accept` | `net.Listen` / `Listener.Accept` | Go hides platform-specific socket setup behind a portable API. |
| `recv`/`send` loops | `net.Conn.Read` / `Write`, `io.Copy` | Reads may return fewer bytes than requested; handle EOF and errors explicitly. |
| `select`/`poll`/`epoll` or Boost.Asio | goroutines per connection or Go's runtime network poller | `net` integrates non-blocking sockets with the runtime. The caller can use straightforward blocking-style code. |
| Boost.Asio `io_context` | goroutines, `net`, channels, and `context` | Go has no separate async executor or `co_await`; runtime scheduling and I/O readiness are integrated. |

Most C++ networking code uses OS APIs or a library such as Boost.Asio; C++20
does not provide a portable networking library equivalent to Go's `net`.

## IPC is not goroutine communication

IPC (inter-process communication) crosses a process boundary. Go channels
communicate between goroutines inside one process and are not IPC.

| Mechanism | Go approach | C++ comparison | Typical use |
|---|---|---|---|
| Child-process pipes | `os/exec`, `Cmd.Stdin`, `Cmd.Stdout`, `StdinPipe` | POSIX `pipe`/`fork`, `popen`, or Boost.Process | Parent and child exchange streams |
| Unix domain socket | `net.Listen("unix", ...)`, `net.Dial("unix", ...)` | `AF_UNIX` / `AF_LOCAL` socket | Local bidirectional communication |
| TCP loopback | `net.Listen("tcp", "127.0.0.1:...")` | TCP socket bound to loopback | Local clients that use a network protocol |
| Named pipe/FIFO | OS-specific APIs or a library | POSIX FIFO / Windows named pipe | Local stream with OS-specific semantics |
| Shared memory | OS-specific mapping plus synchronization | `mmap`, POSIX shared memory, or Windows file mapping | Large shared data with explicit coordination |

This tutorial includes a tested Linux Unix-domain socket example in
[`unix_socket_linux.go`](unix_socket_linux.go). Socket permissions can
restrict local access; remove stale socket files when the server exits.

For finite parent/child input and output, connect standard streams and check
the child's exit status:

```go
cmd := exec.CommandContext(ctx, "worker")
cmd.Stdin = strings.NewReader("request\n")
var response bytes.Buffer
cmd.Stdout = &response
if err := cmd.Run(); err != nil {
	return fmt.Errorf("worker failed: %w", err)
}
```

For streaming, use `StdinPipe`/`StdoutPipe`, close the child's input when
finished, drain output, and call `Wait`. Reading and writing pipes in the
wrong order can deadlock when a pipe buffer fills. Choose UDS for local
client/server APIs, pipes for parent/child streams, and TCP when network
transport or interoperability matters.

Run from the repository root:

```sh
./docker/run.sh run tutorial/ch05_networking
./docker/run.sh test tutorial ./ch05_networking
```
