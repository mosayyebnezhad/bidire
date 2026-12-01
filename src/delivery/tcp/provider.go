package tcpEngine

import (
	"bidire/src/libs"
	engine "bidire/src/service"
	"fmt"
	"strings"
)

type provider struct {
	engine  *engine.MemoryStore
	command []string
}

func StartProviding(command []string, engine *engine.MemoryStore) *provider {
	return &provider{
		engine:  engine,
		command: command,
	}
}

func (p *provider) get() string {

	fmt.Println(p.engine.Showtrace())
	if len(p.command) < 2 {

		return "error fields are empty"

	}
	data, ok := p.engine.Get(p.command[1])

	if !ok {
		return "nil"
	}
	return string(data)
}

func (p *provider) set() string {
	if len(p.command) < 4 {

		return "error fields are empty"

	}
	ttl, ttlerr := libs.ParseTTL(p.command[3])

	if ttlerr != nil {
		return "on set in provider have error"
	}

	p.engine.Set(p.command[1], p.command[2], ttl)
	q, f := p.engine.Get(p.command[1])

	fmt.Println(string(q), f, "ok")
	return "set"
}

func (p *provider) mget() string {
	if len(p.command) < 2 {
		return "error: missing keys"
	}

	keys := p.command[1:]
	answer := p.engine.MGet(keys...)

	var output strings.Builder

	for _, key := range keys {
		value, ok := answer[key]

		if !ok {
			output.WriteString("(nil)")
		} else {
			output.Write(value)
		}

		output.WriteByte('\n')
	}

	return output.String()
}

func (p *provider) mset() string {
	if len(p.command) < 3 {
		return "error fields are empty"
	}

	if (len(p.command)-1)%2 != 0 {
		return "invalid input: expected key-value pairs"
	}

	commands := libs.StringArrayToMapStringByteIgnoreFirst(p.command)

	p.engine.MSet(commands)

	return "set"
}

func (p *provider) getTtlTime() string {

	if len(p.command) != 2 {

		return "error on fields "

	}
	data, ok := p.engine.TTLGet(p.command[1])

	if !ok {
		return "nil"
	}

	return data.String()
}
