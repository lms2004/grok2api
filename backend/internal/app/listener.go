package app

import (
	"net"
	"os"
	"runtime"
	"strings"
)

// listenHTTP keeps the existing TCP listener and supports an explicitly selected
// Unix stream socket. It never removes an existing file or listener to bind.
func listenHTTP(address string) (net.Listener, error) {
	if !strings.HasPrefix(address, "unix:") {
		return net.Listen("tcp", address)
	}
	path := strings.TrimPrefix(address, "unix:")
	listener, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(path, 0600); err != nil {
			listener.Close()
			return nil, err
		}
	}
	return listener, nil
}
