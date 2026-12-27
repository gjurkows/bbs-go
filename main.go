package main

import (
	"fmt"
	"log"
	"net"
)

const defaultPort = 2323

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
		return err
	}

	defer conn.Close()

	log.Printf("Caller connected from %s", conn.RemoteAddr())

	return nil
}
