package main

import (
	tcpEngine "bidire/src/delivery/tcp"
	engine "bidire/src/service"
)

func main() {

	newEngine := engine.New(0)
	tcpEngine.Start("8686", newEngine)

}
