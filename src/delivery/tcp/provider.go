package tcpEngine

import (
	"bidire/src/libs"
	engine "bidire/src/service"
	"fmt"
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
	// p.engine.MGet()
	return "mget !!!"
}

func (p *provider) mset() string {

	if len(p.command) < 3 {

		return "error fields are empty"

	}
	lenOfcommands := len(p.command)

	if (lenOfcommands-1)%2 != 0 {
		return "len of input is not valid input must be mod of 2"
	}

	Newcommands := libs.StringArraytoMapStringByteIgnoreFirst(p.command)

	p.engine.MSet(Newcommands)

	return "set"
}
