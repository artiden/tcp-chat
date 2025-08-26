package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/artiden/tcp-chat/internal/server"
)

func main() {
	host := flag.String("host", getenvDefault("HOST", server.DefaultHost), "host to bind")
	port := flag.Int("port", getenvDefaultInt("PORT", server.DefaultPort), "port to bind")
	flag.Parse()

	addr := fmt.Sprintf("%s:%d", *host, *port)
	srv := server.NewTCPServer(addr)
	if err := srv.Serve(); err != nil {
		log.Fatal(err)
	}
}

func getenvDefault(key string, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvDefaultInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		var n int
		_, err := fmt.Sscanf(v, "%d", &n)
		if err == nil {
			return n
		}
	}
	return def
}
