package main

import (
	"fmt"
	"io"
	"log"
	"net"
)

const C_PORT string = ":8686"

func main() {

	listener, err := net.Listen("tcp", C_PORT)
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	fmt.Println("Bidire listening on", C_PORT)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("accept:", err)
			continue
		}

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	log.Println("Client connected:", conn.RemoteAddr())

	_, err := io.Copy(conn, conn)
	if err != nil {
		log.Println("connection:", err)
	}

	log.Println("Client disconnected:", conn.RemoteAddr())
}
