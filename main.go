package main

import (
	engine "bidire/src/service"
	"fmt"
	"time"
)

func main() {

	// bidire := engine.MemoryStore{Data: map[string]engine.Entry{}}
	bidire := engine.New(22)
	bidire.Set("ali2", "reza morghabi", time.Second)

	fmt.Println(bidire.Get("ali2"))
	getebin, _ := bidire.TTLGet("ali2")
	fmt.Println(getebin)

	time.Sleep(time.Second)

	fmt.Println(bidire.Get("ali2"))
	getebin2, _ := bidire.TTLGet("ali2")
	fmt.Println(getebin2)

	// fmt.Println(bidire.Data)

}
