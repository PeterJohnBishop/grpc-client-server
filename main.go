package main

import (
	"flag"
	"log"

	"github.com/peterjohnbishop/grpc-client-server/client"
	"github.com/peterjohnbishop/grpc-client-server/server"
)

func main() {
	mode := flag.String("mode", "server", "run mode: server or client")
	flag.Parse()

	switch *mode {
	case "server":
		server.ServeGrpc()
	case "client":
		client.TestGrpcAPI()
	default:
		log.Fatalf("unknown mode %q (use 'server' or 'client')", *mode)
	}
}
