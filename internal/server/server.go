package server

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"

	"github.com/artiden/tcp-chat/internal/protocol"
	"github.com/artiden/tcp-chat/internal/util"
)

const (
	DefaultHost   = "0.0.0.0"
	DefaultPort   = 9000
	SendQueueSize = 64
)

func NewBufferedWriter(conn net.Conn) *bufio.Writer {
	return bufio.NewWriterSize(conn, 16*1024)
}

type TCPServer struct {
	Addr string
	Hub  *Hub
}

func NewTCPServer(addr string) *TCPServer {
	return &TCPServer{
		Addr: addr,
		Hub:  NewHub(),
	}
}

func (s *TCPServer) Serve() error {
	ln, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	log.Printf("[server] listening on %s", s.Addr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("[server] accept error: %v", err)
			continue
		}
		id, err := util.RandID(util.DefaultIDLength)
		if err != nil {
			log.Printf("[server] id error: %v", err)
			_ = conn.Close()
			continue
		}

		client := &Client{
			ID:     id,
			Conn:   conn,
			SendCh: make(chan protocol.Message, SendQueueSize),
		}
		s.Hub.Add(client)

		// Send hello to the newly connected client.
		hello := protocol.Message{
			Type: protocol.TypeHello,
			From: "server",
			Body: id,
		}
		go StartClientWriter(client)
		bw := NewBufferedWriter(conn)
		_ = protocol.Encode(bw, &hello)
		_ = bw.Flush()

		go s.handleConn(client)
	}
}

func (s *TCPServer) handleConn(c *Client) {
	defer func() {
		s.Hub.Remove(c.ID)
		log.Printf("[server] client %s disconnected", c.ID)
	}()

	log.Printf("[server] client %s connected from %s", c.ID, c.Conn.RemoteAddr())

	br := bufio.NewReaderSize(c.Conn, 16*1024)
	for {
		var msg protocol.Message
		if err := protocol.Decode(br, &msg); err != nil {
			// connection closed or bad frame
			return
		}
		msg.Body = strings.TrimSpace(msg.Body)
		switch msg.Type {
		case protocol.TypeBroadcast:
			s.Hub.Broadcast(c.ID, msg.Body)
		case protocol.TypeDirect:
			if len(msg.To) == 0 {
				// Inform sender about bad request
				c.SendCh <- protocol.Message{Type: protocol.TypeError, From: "server", Body: "missing recipients"}
				continue
			}
			if err := s.Hub.SendTo(c.ID, msg.To, msg.Body); err != nil {
				c.SendCh <- protocol.Message{Type: protocol.TypeError, From: "server", Body: err.Error()}
			}
		default:
			c.SendCh <- protocol.Message{Type: protocol.TypeError, From: "server", Body: protocol.ErrUnknownType.Error()}
		}
	}
}
