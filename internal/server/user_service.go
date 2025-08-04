package server

import (
	"context"

	pb "github.com/satoshi0ta/go-protoc/api/protos"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserServiceServer struct {
	pb.UnimplementedUserServiceServer
	// TODO: データベース接続やリポジトリを追加
}

func NewUserServiceServer() *UserServiceServer {
	return &UserServiceServer{
		// TODO: データベース接続の初期化
	}
}

func (s *UserServiceServer) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	// TODO: データベースからユーザー一覧を取得
	return nil, status.Error(codes.Unimplemented, "method not implemented")
}

func (s *UserServiceServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
	// TODO: データベースからユーザーを取得
	return nil, status.Error(codes.Unimplemented, "method not implemented")
}

func (s *UserServiceServer) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.User, error) {
	if req.User == nil {
		return nil, status.Error(codes.InvalidArgument, "user is required")
	}

	if req.User.UserId == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	// TODO: データベースにユーザーを作成
	return nil, status.Error(codes.Unimplemented, "method not implemented")
}

func (s *UserServiceServer) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.User, error) {
	if req.User == nil {
		return nil, status.Error(codes.InvalidArgument, "user is required")
	}

	// TODO: データベースでユーザーを更新
	return nil, status.Error(codes.Unimplemented, "method not implemented")
}

func (s *UserServiceServer) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.DeleteUserResponse, error) {
	// TODO: データベースからユーザーを削除
	return nil, status.Error(codes.Unimplemented, "method not implemented")
}