//go:build linux

package main

import (
	"io"
	"net"
)

func echoUnixOne(listener *net.UnixListener) error {
	connection, err := listener.AcceptUnix()
	if err != nil {
		return err
	}
	defer connection.Close()
	_, err = io.Copy(connection, connection)
	return err
}
