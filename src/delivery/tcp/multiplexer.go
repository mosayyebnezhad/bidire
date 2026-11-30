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

	case "SVIGIR":
		return provider.mget()

	case "fokon":
		return provider.set()

	case "SFOKON":
		return provider.mset()

	default:
		return "have error"
	}

}

// BOMON user:11:name 1200

// SFOKON user:11:name sara user:12:name alex
