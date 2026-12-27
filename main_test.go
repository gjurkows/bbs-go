package main

import (
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func TestServeReturnsErrorWhenListenerIsClosed(t *testing.T) {
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatal(err)
	}

	listener.Close()

	if err := serve(listener); !errors.Is(err, net.ErrClosed) {
		t.Fatalf("expected %v, got %v", net.ErrClosed, err)
	}
}

func TestServeGreetsThenHangsUp(t *testing.T) {
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatal(err)
	}

	defer listener.Close()

	client, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	defer client.Close()

	if err := serve(listener); err != nil {
		t.Fatal(err)
	}

	client.SetReadDeadline(time.Now().Add(time.Second))

	data, err := io.ReadAll(client)
	if err != nil {
		t.Fatalf("reading greeting: %v (got %q so far)", err, data)
	}

	want := greeting
	got := string(data)
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}
