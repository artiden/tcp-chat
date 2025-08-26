package protocol

import "errors"

var (
	ErrInvalidLength  = errors.New("invalid length prefix")
	ErrTooLarge       = errors.New("payload too large")
	ErrShortRead      = errors.New("short read")
	ErrReadFrame      = errors.New("failed to read frame")
	ErrWriteFrame     = errors.New("failed to write frame")
	ErrUnknownType    = errors.New("unknown message type")
	ErrClientNotFound = errors.New("client not found")
)
