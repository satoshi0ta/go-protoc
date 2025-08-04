package server

import (
	"context"
	"testing"

	pb "github.com/satoshi0ta/go-protoc/api/protos"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestUserServiceServer_CreateUser(t *testing.T) {
	server := NewUserServiceServer()
	ctx := context.Background()

	user := &pb.User{
		UserId: "test-user-1",
		Name:   "Test User",
		Email:  "test@example.com",
	}

	req := &pb.CreateUserRequest{User: user}
	resp, err := server.CreateUser(ctx, req)

	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	if resp.UserId != user.UserId {
		t.Errorf("Expected user_id %s, got %s", user.UserId, resp.UserId)
	}

	if resp.Name != user.Name {
		t.Errorf("Expected name %s, got %s", user.Name, resp.Name)
	}

	if resp.Email != user.Email {
		t.Errorf("Expected email %s, got %s", user.Email, resp.Email)
	}
}

func TestUserServiceServer_GetUser(t *testing.T) {
	server := NewUserServiceServer()
	ctx := context.Background()

	user := &pb.User{
		UserId: "test-user-1",
		Name:   "Test User",
		Email:  "test@example.com",
	}

	createReq := &pb.CreateUserRequest{User: user}
	_, err := server.CreateUser(ctx, createReq)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	getReq := &pb.GetUserRequest{UserId: user.UserId}
	resp, err := server.GetUser(ctx, getReq)

	if err != nil {
		t.Fatalf("GetUser failed: %v", err)
	}

	if resp.UserId != user.UserId {
		t.Errorf("Expected user_id %s, got %s", user.UserId, resp.UserId)
	}
}

func TestUserServiceServer_GetUser_NotFound(t *testing.T) {
	server := NewUserServiceServer()
	ctx := context.Background()

	req := &pb.GetUserRequest{UserId: "non-existent"}
	_, err := server.GetUser(ctx, req)

	if err == nil {
		t.Fatal("Expected error for non-existent user")
	}

	st, ok := status.FromError(err)
	if !ok {
		t.Fatal("Expected gRPC status error")
	}

	if st.Code() != codes.NotFound {
		t.Errorf("Expected status code %v, got %v", codes.NotFound, st.Code())
	}
}

func TestUserServiceServer_ListUsers(t *testing.T) {
	server := NewUserServiceServer()
	ctx := context.Background()

	user1 := &pb.User{UserId: "user-1", Name: "User 1", Email: "user1@example.com"}
	user2 := &pb.User{UserId: "user-2", Name: "User 2", Email: "user2@example.com"}

	_, err := server.CreateUser(ctx, &pb.CreateUserRequest{User: user1})
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	_, err = server.CreateUser(ctx, &pb.CreateUserRequest{User: user2})
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	req := &pb.ListUsersRequest{}
	resp, err := server.ListUsers(ctx, req)

	if err != nil {
		t.Fatalf("ListUsers failed: %v", err)
	}

	if len(resp.Users) != 2 {
		t.Errorf("Expected 2 users, got %d", len(resp.Users))
	}
}

func TestUserServiceServer_DeleteUser(t *testing.T) {
	server := NewUserServiceServer()
	ctx := context.Background()

	user := &pb.User{
		UserId: "test-user-1",
		Name:   "Test User",
		Email:  "test@example.com",
	}

	createReq := &pb.CreateUserRequest{User: user}
	_, err := server.CreateUser(ctx, createReq)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	deleteReq := &pb.DeleteUserRequest{UserId: user.UserId}
	_, err = server.DeleteUser(ctx, deleteReq)

	if err != nil {
		t.Fatalf("DeleteUser failed: %v", err)
	}

	getReq := &pb.GetUserRequest{UserId: user.UserId}
	_, err = server.GetUser(ctx, getReq)

	if err == nil {
		t.Fatal("Expected error for deleted user")
	}

	st, ok := status.FromError(err)
	if !ok {
		t.Fatal("Expected gRPC status error")
	}

	if st.Code() != codes.NotFound {
		t.Errorf("Expected status code %v, got %v", codes.NotFound, st.Code())
	}
}