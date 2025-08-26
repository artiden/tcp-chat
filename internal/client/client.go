package client

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"

	"github.com/artiden/tcp-chat/internal/protocol"
)

type Client struct {
	Conn   net.Conn
	ID     string
	Reader *bufio.Reader
	Writer *bufio.Writer
}

func New(addr string) (*Client, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("dial: %w", err)
	}
	c := &Client{
		Conn:   conn,
		Reader: bufio.NewReaderSize(conn, 16*1024),
		Writer: bufio.NewWriterSize(conn, 16*1024),
	}
	var hello protocol.Message
	if err := protocol.Decode(c.Reader, &hello); err != nil {
		_ = conn.Close()
		return nil, err
	}
	if hello.Type != protocol.TypeHello {
		_ = conn.Close()
		return nil, fmt.Errorf("unexpected first message: %s", hello.Type)
	}
	c.ID = strings.TrimSpace(hello.Body)
	log.Printf("[client] assigned id: %s", c.ID)
	return c, nil
}

func (c *Client) Close() error {
	return c.Conn.Close()
}

func (c *Client) SendBroadcast(body string) error {
	msg := protocol.Message{
		Type: protocol.TypeBroadcast,
		From: c.ID,
		Body: body,
	}
	return protocol.Encode(c.Writer, &msg)
}

func (c *Client) SendDirect(to []string, body string) error {
	msg := protocol.Message{
		Type: protocol.TypeDirect,
		From: c.ID,
		To:   to,
		Body: body,
	}
	return protocol.Encode(c.Writer, &msg)
}

func (c *Client) Flush() error {
	return c.Writer.Flush()
}

func (c *Client) RunReader() {
	for {
		var msg protocol.Message
		if err := protocol.Decode(c.Reader, &msg); err != nil {
			log.Printf("[client] read error: %v", err)
			return
		}
		switch msg.Type {
		case protocol.TypeBroadcast:
			fmt.Printf("[broadcast] %s: %s\n", msg.From, msg.Body)
		case protocol.TypeDirect:
			fmt.Printf("[direct] %s -> %s: %s\n", msg.From, strings.Join(msg.To, ","), msg.Body)
		case protocol.TypeSystem:
			fmt.Printf("[system] %s\n", msg.Body)
		case protocol.TypeError:
			fmt.Printf("[error] %s\n", msg.Body)
		default:
			fmt.Printf("[unknown] %+v\n", msg)
		}
	}
}

func (c *Client) RunInteractive() {
	go c.RunReader()

	in := bufio.NewScanner(os.Stdin)
	fmt.Printf("Your ID: %s\n", c.ID)
	fmt.Println("Commands:")
	fmt.Println("  /b <text>                broadcast")
	fmt.Println("  /d <id1,id2,...> <text>  direct")
	fmt.Println("  /quit                    exit")
	for {
		fmt.Print("> ")
		if !in.Scan() {
			break
		}
		line := strings.TrimSpace(in.Text())
		if line == "" {
			continue
		}
		if line == "/quit" {
			break
		}
		if strings.HasPrefix(line, "/b ") {
			body := strings.TrimSpace(strings.TrimPrefix(line, "/b "))
			if body == "" {
				fmt.Println("empty message")
				continue
			}
			if err := c.SendBroadcast(body); err != nil {
				log.Printf("send error: %v", err)
			}
			_ = c.Flush()
			continue
		}
		if strings.HasPrefix(line, "/d ") {
			rest := strings.TrimSpace(strings.TrimPrefix(line, "/d "))
			idx := strings.IndexByte(rest, ' ')
			if idx <= 0 {
				fmt.Println("usage: /d <id1,id2,...> <text>")
				continue
			}
			ids := strings.Split(rest[:idx], ",")
			body := strings.TrimSpace(rest[idx+1:])
			if body == "" {
				fmt.Println("empty message")
				continue
			}
			if err := c.SendDirect(ids, body); err != nil {
				log.Printf("send error: %v", err)
			}
			_ = c.Flush()
			continue
		}
		fmt.Println("unknown command")
	}
}
