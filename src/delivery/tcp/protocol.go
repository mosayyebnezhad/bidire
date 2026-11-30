package tcpEngine

type tcpProto struct {
	command string
}

func NewTcpProtocol(message string) *tcpProto {
	return &tcpProto{
		command: message,
	}
}

func (s *tcpProto) answer() string {

	return s.mux()
}
