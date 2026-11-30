package tcpEngine

import (
	engine "bidire/src/service"
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
)

func Start(C_PORT string, engine *engine.MemoryStore) {

	C_PORT = fmt.Sprintf(":%s", C_PORT)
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

		go handleConnection(conn, engine)
	}
}

func handleConnection(conn net.Conn, engine *engine.MemoryStore) {
	defer conn.Close()

	log.Println("Client connected:", conn.RemoteAddr())

	reader := bufio.NewReader(conn)

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			if err != io.EOF {
				log.Println("read:", err)
			}
			break
		}

		fmt.Printf("Received from %s: %s", conn.RemoteAddr(), message)

		tcpp := NewTcpProtocol(message)

		loadMessage := tcpp.answer(engine)
		_, err = conn.Write([]byte(fmt.Sprintf("%s \n", loadMessage)))
		if err != nil {
			log.Println("write:", err)
			break
		}
	}

	log.Println("Client disconnected:", conn.RemoteAddr())
}
