// Package client tests the gRPC api
package client

import (
	"context"
	"log"
	"time"

	pb "github.com/peterjohnbishop/grpc-client-server/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestGrpcAPI() {
	conn, err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewAuthServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Create
	created, err := client.CreateUser(ctx, &pb.CreateUserRequest{Username: "alice", Password: "secret"})
	if err != nil {
		log.Fatalf("create: %v", err)
	}
	log.Printf("Created: id=%d username=%s", created.GetId(), created.GetUsername())

	// Read
	user, err := client.GetUser(ctx, &pb.GetUserRequest{Id: created.GetId()})
	log.Printf("Read: id=%d username=%s (err=%v)", user.GetId(), user.GetUsername(), err)

	// Login
	loginResp, err := client.Login(ctx, &pb.LoginRequest{Username: "alice", Password: "secret"})
	log.Printf("Login token: %s (err=%v)", loginResp.GetToken(), err)

	// Update
	updated, err := client.UpdateUser(ctx, &pb.UpdateUserRequest{Id: created.GetId(), Username: "alice2"})
	log.Printf("Updated: username=%s (err=%v)", updated.GetUsername(), err)

	// Delete
	delResp, err := client.DeleteUser(ctx, &pb.DeleteUserRequest{Id: created.GetId()})
	log.Printf("Deleted: %v (err=%v)", delResp.GetDeleted(), err)
}
