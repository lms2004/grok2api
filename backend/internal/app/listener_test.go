package app

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestUnixHTTPListenerDoesNotBindTCPOrReplaceFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "grok.sock")
	listener, err := listenHTTP("unix:" + path)
	if err != nil {
		t.Fatal(err)
	}
	if listener.Addr().Network() != "unix" {
		t.Fatal("unexpected TCP listener")
	}
	connection, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	connection.Close()
	if _, err := listenHTTP("unix:" + path); err == nil {
		t.Fatal("replaced a live socket")
	}
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("retain"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := listenHTTP("unix:" + path); err == nil {
		t.Fatal("replaced a regular file")
	}
	body, _ := os.ReadFile(path)
	if string(body) != "retain" {
		t.Fatal("existing file changed")
	}
	tcp, err := listenHTTP("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	tcp.Close()
}
