package main

import (
	"fmt"
	"log"
	"net"
)

const defaultPort = 2323
const greeting = "Welcome!\r\n"

func main() {
	addr := fmt.Sprintf("localhost:%d", defaultPort)

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal("Error listening: ", err)
	}

	log.Printf("Listening on %s", addr)

	defer func() {
		if err := listener.Close(); err != nil {
			log.Println("Error closing listener:", err)
			return
		}
		log.Println("Server closed")
	}()

	if err = serve(listener); err != nil {
		log.Println("Error serving:", err)
	}
}

func serve(listener net.Listener) error {
	conn, err := listener.Accept()
	if err != nil {
		return fmt.Errorf("accepting connection: %w", err)
	}

	defer conn.Close()

	log.Printf("Caller connected from %s", conn.RemoteAddr())

	_, err = fmt.Fprint(conn, greeting)
	if err != nil {
		return fmt.Errorf("sending greeting: %w", err)
	}

	return nil
}
