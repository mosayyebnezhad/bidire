package tcpEngine

import engine "bidire/src/service"

type tcpProto struct {
	command string
}

func NewTcpProtocol(message string) *tcpProto {
	return &tcpProto{
		command: message,
	}
}

func (s *tcpProto) answer(engine *engine.MemoryStore) string {

	return s.mux(engine)
}
