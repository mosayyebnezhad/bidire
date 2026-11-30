package main

import (
	tcpEngine "bidire/src/delivery/tcp"
)

func main() {
	tcpEngine.Start("8682")

	// fmt.Println(strings.Fields("SFOKON user:11:name sara user:12:name alex"))

}
