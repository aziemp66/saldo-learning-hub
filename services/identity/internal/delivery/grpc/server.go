// Package grpc is the Identity delivery layer: it implements the generated
// IdentityServer, parsing wire ids, calling the usecase, and mapping domain
// errors to gRPC status codes via pkg/apperror.
package grpc

import (
	"context"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	identityv1 "github.com/aziemp66/saldo-learning-hub/api/grpc/gen/v1/identity"
	"github.com/aziemp66/saldo-learning-hub/pkg/apperror"
	"github.com/aziemp66/saldo-learning-hub/services/identity/internal/domain"
)

// Server adapts the Identity usecase to the gRPC contract.
type Server struct {
	identityv1.UnimplementedIdentityServer
	uc domain.UserUsecase
}

// NewServer builds the gRPC delivery server.
func NewServer(uc domain.UserUsecase) *Server { return &Server{uc: uc} }

func toProtoUser(u domain.User) *identityv1.User {
	return &identityv1.User{
		Id:        u.ID.String(),
		PublicId:  u.PublicID.String(),
		Email:     u.Email,
		FullName:  u.FullName,
		CreatedAt: u.CreatedAt.Format(time.RFC3339),
		UpdatedAt: u.UpdatedAt.Format(time.RFC3339),
	}
}

func (s *Server) CreateUser(ctx context.Context, req *identityv1.CreateUserRequest) (*identityv1.User, error) {
	if req.GetEmail() == "" || req.GetFullName() == "" {
		return nil, status.Error(codes.InvalidArgument, "email and full_name are required")
	}
	u, err := s.uc.Create(ctx, req.GetEmail(), req.GetFullName())
	if err != nil {
		return nil, apperror.GRPCStatus(err)
	}
	return toProtoUser(u), nil
}

func (s *Server) GetUser(ctx context.Context, req *identityv1.GetUserRequest) (*identityv1.User, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid id")
	}
	u, err := s.uc.Get(ctx, id)
	if err != nil {
		return nil, apperror.GRPCStatus(err)
	}
	return toProtoUser(u), nil
}

func (s *Server) GetUserByPublicID(ctx context.Context, req *identityv1.GetUserByPublicIDRequest) (*identityv1.User, error) {
	pid, err := uuid.Parse(req.GetPublicId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid public_id")
	}
	u, err := s.uc.GetByPublicID(ctx, pid)
	if err != nil {
		return nil, apperror.GRPCStatus(err)
	}
	return toProtoUser(u), nil
}

func (s *Server) ListUsers(ctx context.Context, req *identityv1.ListUsersRequest) (*identityv1.ListUsersResponse, error) {
	users, err := s.uc.List(ctx, req.GetPage(), req.GetSize())
	if err != nil {
		return nil, apperror.GRPCStatus(err)
	}
	out := make([]*identityv1.User, 0, len(users))
	for _, u := range users {
		out = append(out, toProtoUser(u))
	}
	return &identityv1.ListUsersResponse{Users: out}, nil
}

func (s *Server) UpdateUser(ctx context.Context, req *identityv1.UpdateUserRequest) (*identityv1.User, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid id")
	}
	if req.GetFullName() == "" {
		return nil, status.Error(codes.InvalidArgument, "full_name is required")
	}
	u, err := s.uc.Rename(ctx, id, req.GetFullName())
	if err != nil {
		return nil, apperror.GRPCStatus(err)
	}
	return toProtoUser(u), nil
}

func (s *Server) DeleteUser(ctx context.Context, req *identityv1.DeleteUserRequest) (*identityv1.DeleteUserResponse, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid id")
	}
	if err := s.uc.Delete(ctx, id); err != nil {
		return nil, apperror.GRPCStatus(err)
	}
	return &identityv1.DeleteUserResponse{}, nil
}
