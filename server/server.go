// Package server implements a gRPC api with sqlite storage
package server

import (
	"log"
	"net"

	pb "github.com/peterjohnbishop/grpc-client-server/proto"
	"github.com/peterjohnbishop/grpc-client-server/server/db"
	"google.golang.org/grpc"
)

func ServeGrpc() {
	db, err := db.ConnectSqlite()
	if err != nil {
		log.Fatalf("ConnectSqlite() error: %v", err)
	}
	defer db.Close()

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterAuthServiceServer(s, &server{db: db})
	log.Fatal(s.Serve(lis))
}
