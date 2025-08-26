package protocol

const (
	// Wire format: 2 bytes big-endian length (max 65535) + x bytes message payload.
	// Content payload is UTF-8 JSON of Message struct.
	LengthFieldSize = 2
	MaxPayloadSize  = 65535
)

const (
	// Message types
	TypeHello     = "hello"
	TypeBroadcast = "broadcast"
	TypeDirect    = "direct"
	TypeSystem    = "system"
	TypeError     = "error"
)
