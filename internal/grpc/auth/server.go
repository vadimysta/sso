package auth

import (
	"context"

	"google.golang.org/grpc"

	ssov1 "github.com/vadimysta/protos/gen/go/sso"
	"github.com/vadimysta/sso/internal/services/auth"
)

type serverAPI struct {
	ssov1.UnimplementedAuthServer
	auth auth.Auth // Dependency on the service interface
}

// Register registers the gRPC server for the auth service.
func Register(gRPCServer *grpc.Server, auth auth.Auth) {
	ssov1.RegisterAuthServer(gRPCServer, &serverAPI{auth: auth})
}

func (s *serverAPI) Login(ctx context.Context, req *ssov1.LoginRequest) (*ssov1.LoginResponse, error) {
	token, err := s.auth.Login(ctx, req.GetEmail(), req.GetPassword(), int(req.GetAppId()))
	if err != nil {
		// TODO: Convert service error to gRPC error
		return nil, err
	}

	return &ssov1.LoginResponse{Token: token}, nil
}

func (s *serverAPI) Register(ctx context.Context, req *ssov1.RegisterRequest) (*ssov1.RegisterResponse, error) {
	userID, err := s.auth.Register(ctx, req.GetEmail(), req.GetPassword())
	if err != nil {
		// TODO: Convert service error to gRPC error
		return nil, err
	}

	return &ssov1.RegisterResponse{UserId: userID}, nil
}

func (s *serverAPI) IsAdmin(ctx context.Context, req *ssov1.IsAdminRequest) (*ssov1.IsAdminResponse, error) {
	isAdmin, err := s.auth.IsAdmin(ctx, req.GetUserId())
	if err != nil {
		// TODO: Convert service error to gRPC error
		return nil, err
	}

	return &ssov1.IsAdminResponse{IsAdmin: isAdmin}, nil
}

// Logout is not in the Auth service interface yet. Adding a placeholder.
func (s *serverAPI) Logout(ctx context.Context, req *ssov1.LogoutRequest) (*ssov1.LogoutResponse, error) {
	// TODO: Add Logout to the Auth service interface and implement it.
	return &ssov1.LogoutResponse{Success: true}, nil
}