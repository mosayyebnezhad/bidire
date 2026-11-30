package main

import (
	tcpEngine "bidire/src/delivery/tcp"
	engine "bidire/src/service"
)

func main() {
	newEngine := engine.New(0)
	tcpEngine.Start("8682", newEngine)

	// fmt.Println(strings.Fields("SFOKON user:11:name sara user:12:name alex"))

}
