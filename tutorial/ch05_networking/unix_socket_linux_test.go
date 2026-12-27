//go:build linux

package main

import (
	"io"
	"net"
	"path/filepath"
	"testing"
)

func TestUnixSocketEcho(t *testing.T) {
	socketPath := filepath.Join(t.TempDir(), "echo.sock")
	address := &net.UnixAddr{Name: socketPath, Net: "unix"}
	listener, err := net.ListenUnix("unix", address)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- echoUnixOne(listener)
	}()

	connection, err := net.DialUnix("unix", nil, address)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	if _, err := io.WriteString(connection, "local IPC"); err != nil {
		t.Fatal(err)
	}
	if err := connection.CloseWrite(); err != nil {
		t.Fatal(err)
	}
	response, err := io.ReadAll(connection)
	if err != nil {
		t.Fatal(err)
	}
	if string(response) != "local IPC" {
		t.Fatalf("response = %q, want %q", response, "local IPC")
	}
	if err := connection.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-serverErr; err != nil {
		t.Fatal(err)
	}
}
