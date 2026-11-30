package tcpEngine

import (
	"bidire/src/extention"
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
	if len(p.command) < 3 {

		return "error fields are empty"

	}
	ttl, ttlerr := extention.ParseTTL(p.command[3])

	if ttlerr != nil {
		return "error"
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
	// p.engine.MSet()

	return "mset !!!"
}
