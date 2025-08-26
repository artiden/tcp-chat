package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/artiden/tcp-chat/internal/client"
)

func main() {
	addr := flag.String("addr", getenvDefault("SERVER_ADDR", "127.0.0.1:9000"), "server address host:port")
	mode := flag.String("mode", getenvDefault("MODE", "interactive"), "interactive | broadcast | direct")
	toRaw := flag.String("to", getenvDefault("TO", ""), "comma separated recipient IDs (for direct)")
	body := flag.String("body", getenvDefault("BODY", "Hello"), "message body (non-interactive modes)")
	flag.Parse()

	c, err := client.New(*addr)
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	switch strings.ToLower(*mode) {
	case "interactive":
		c.RunInteractive()
	case "broadcast":
		if err := c.SendBroadcast(*body); err != nil {
			log.Fatal(err)
		}
		_ = c.Flush()
		fmt.Println("sent broadcast:", *body)
	case "direct":
		if *toRaw == "" {
			log.Fatal("missing -to (comma separated IDs)")
		}
		ids := strings.Split(*toRaw, ",")
		if err := c.SendDirect(ids, *body); err != nil {
			log.Fatal(err)
		}
		_ = c.Flush()
		fmt.Println("sent direct to", *toRaw+":", *body)
	default:
		log.Fatal("unknown mode")
	}
}

func getenvDefault(key string, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
