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

	if err := serve(listener); err == nil {
		t.Fatal("expected an error, got nil")
	}
}

func TestServeHangsUpAfterAccepting(t *testing.T) {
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

	buf := make([]byte, 1)
	_, err = client.Read(buf)
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected io.EOF, got %v", err)
	}
}
