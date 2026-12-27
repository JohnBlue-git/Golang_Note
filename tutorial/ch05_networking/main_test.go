package main

import (
	"io"
	"net"
	"testing"
)

func TestEchoOne(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- echoOne(listener)
	}()

	connection, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	tcp := connection.(*net.TCPConn)
	if _, err := io.WriteString(tcp, "echo"); err != nil {
		t.Fatal(err)
	}
	if err := tcp.CloseWrite(); err != nil {
		t.Fatal(err)
	}
	response, err := io.ReadAll(tcp)
	if err != nil {
		t.Fatal(err)
	}
	if string(response) != "echo" {
		t.Fatalf("response = %q, want %q", response, "echo")
	}
	if err := tcp.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-serverErr; err != nil {
		t.Fatal(err)
	}
}
