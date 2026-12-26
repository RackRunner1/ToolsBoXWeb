package server

import (
	"errors"
	"net"
	"testing"
	"time"
)

func TestLimitListenerBoundsConnections(t *testing.T) {
	inner, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	l := limitListener(inner, 1)
	defer l.Close()

	for range 2 {
		client, err := net.Dial("tcp", inner.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
	}

	accepted := make(chan net.Conn)
	failed := make(chan error, 1)
	accept := func() {
		conn, err := l.Accept()
		if err != nil {
			failed <- err
			return
		}
		accepted <- conn
	}

	go accept()
	first := <-accepted
	go accept()
	select {
	case <-accepted:
		t.Fatal("accepted a connection above the limit")
	case <-time.After(100 * time.Millisecond):
	}

	first.Close()
	select {
	case second := <-accepted:
		defer second.Close()
	case <-time.After(time.Second):
		t.Fatal("closing a connection did not free its slot")
	}

	go accept()
	l.Close()
	select {
	case err := <-failed:
		if !errors.Is(err, net.ErrClosed) {
			t.Errorf("Accept error = %v; want net.ErrClosed", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Close did not unblock Accept")
	}
}
