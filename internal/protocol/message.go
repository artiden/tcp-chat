package protocol

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
)

// Message is the application-level payload carried inside the framed transport.
// It encapsulates everything server and clients need to route and process messages.
type Message struct {
	Type string   `json:"type"`
	From string   `json:"from,omitempty"`
	To   []string `json:"to,omitempty"`
	Body string   `json:"body,omitempty"`
}

func Encode(w io.Writer, msg *Message) error {
	payload, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	if len(payload) > MaxPayloadSize {
		return ErrTooLarge
	}

	var hdr [LengthFieldSize]byte
	binary.BigEndian.PutUint16(hdr[:], uint16(len(payload)))

	if bw, ok := w.(*bufio.Writer); ok {
		if _, err := bw.Write(hdr[:]); err != nil {
			return ErrWriteFrame
		}
		if _, err := bw.Write(payload); err != nil {
			return ErrWriteFrame
		}
		return bw.Flush()
	}

	buf := bytes.NewBuffer(make([]byte, 0, len(hdr)+len(payload)))
	buf.Write(hdr[:])
	buf.Write(payload)
	_, err = io.Copy(w, buf)
	if err != nil {
		return ErrWriteFrame
	}
	return nil
}

func Decode(r io.Reader, out *Message) error {
	var hdr [LengthFieldSize]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return ErrReadFrame
	}
	n := int(binary.BigEndian.Uint16(hdr[:]))
	if n < 0 || n > MaxPayloadSize {
		return ErrInvalidLength
	}
	payload := make([]byte, n)
	if _, err := io.ReadFull(r, payload); err != nil {
		return ErrShortRead
	}
	if err := json.Unmarshal(payload, out); err != nil {
		return err
	}
	return nil
}
