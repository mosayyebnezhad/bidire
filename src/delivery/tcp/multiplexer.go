package tcpEngine

import (
	engine "bidire/src/service"
	"fmt"
	"strings"
)

func (s *tcpProto) mux(engine *engine.MemoryStore) string {

	cmd := s.command
	// cmd := "SFOKON user:11:name sara user:12:name alex"

	fields := strings.Fields(cmd)

	provider := StartProviding(fields, engine)

	fmt.Println("triggerd()", fields[0])
	switch fields[0] {
	case "vigir":
		return provider.get()

	case "svigir":
		return provider.mget()

	case "bomon":
		return provider.getTtlTime()

	case "fokon":
		return provider.set()

	case "sfokon":
		return provider.mset()

	default:
		return "re try"
	}

}

// BOMON user:11:name 1200

// SFOKON user:11:name sara user:12:name alex
