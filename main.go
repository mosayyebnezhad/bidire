package main

import (
	restEngine "bidire/src/delivery/rest"
	tcpEngine "bidire/src/delivery/tcp"
	engine "bidire/src/service"
	"log"
	"runtime/debug"
	"time"
)

func main() {

	newEngine := engine.New(0)

	go runServer("TCP", func() {
		tcpEngine.Start("8681", newEngine)
	})

	go runServer("REST", func() {
		restEngine.Start("8686", newEngine)
	})

	select {}

}

func runServer(name string, start func()) {
	for {
		func() {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("[%s] panic: %v", name, r)
					debug.PrintStack()
				}
			}()

			start()
		}()

		log.Printf("[%s] restarting...", name)
		time.Sleep(2 * time.Second)
	}
}
