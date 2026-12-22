// Implements server side authentication services
package server

import (
	"context"
	"database/sql"
	"errors"

	pb "github.com/peterjohnbishop/grpc-client-server/proto"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type server struct {
	pb.UnimplementedAuthServiceServer
	db *sql.DB
}

func (s *server) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.UserResponse, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.GetPassword()), bcrypt.DefaultCost)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to hash password")
	}

	res, err := s.db.ExecContext(ctx, "INSERT INTO users (username, password_hash) VALUES (?, ?)", req.GetUsername(), string(hash))
	if err != nil {
		return nil, status.Error(codes.AlreadyExists, "username already exists")
	}

	id, _ := res.LastInsertId()
	return &pb.UserResponse{Id: id, Username: req.GetUsername()}, nil
}

func (s *server) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.UserResponse, error) {
	var u pb.UserResponse
	err := s.db.QueryRowContext(ctx, "SELECT id, username FROM users WHERE id = ?", req.GetId()).Scan(&u.Id, &u.Username)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "user not found")
	} else if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &u, nil
}

func (s *server) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UserResponse, error) {
	if req.GetPassword() != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(req.GetPassword()), bcrypt.DefaultCost)
		if err != nil {
			return nil, status.Error(codes.Internal, "failed to hash password")
		}
		_, err = s.db.ExecContext(ctx, "UPDATE users SET username = ?, password_hash = ? WHERE id = ?", req.GetUsername(), string(hash), req.GetId())
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
	} else {
		_, err := s.db.ExecContext(ctx, "UPDATE users SET username = ? WHERE id = ?", req.GetUsername(), req.GetId())
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
	}
	return &pb.UserResponse{Id: req.GetId(), Username: req.GetUsername()}, nil
}

func (s *server) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.DeleteUserResponse, error) {
	res, err := s.db.ExecContext(ctx, "DELETE FROM users WHERE id = ?", req.GetId())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	rows, _ := res.RowsAffected()
	return &pb.DeleteUserResponse{Deleted: rows > 0}, nil
}

func (s *server) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	var id int64
	var hash string
	err := s.db.QueryRowContext(ctx, "SELECT id, password_hash FROM users WHERE username = ?", req.GetUsername()).Scan(&id, &hash)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.GetPassword())); err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid credentials")
	}

	// Plug in generateToken(strconv.FormatInt(id, 10), "user") from your JWT helper here
	token := "jwt-token-placeholder"
	return &pb.LoginResponse{Token: token}, nil
}
