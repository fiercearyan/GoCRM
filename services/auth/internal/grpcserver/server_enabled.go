//go:build grpc

package grpcserver

import (
	"context"
	"net"

	authv1 "github.com/gocrm/services/auth/internal/grpcserver/genpb/authv1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// grpcImpl adapts the application Introspector to the generated server.
type grpcImpl struct {
	authv1.UnimplementedAuthServiceServer
	app Introspector
}

func (s *grpcImpl) ValidateToken(ctx context.Context, req *authv1.ValidateTokenRequest) (*authv1.ValidateTokenResponse, error) {
	userID, orgID, perms, err := s.app.ValidateToken(ctx, req.GetToken())
	if err != nil {
		return &authv1.ValidateTokenResponse{Valid: false}, nil
	}
	return &authv1.ValidateTokenResponse{
		Valid:          true,
		UserId:         userID,
		OrganizationId: orgID,
		Permissions:    perms,
	}, nil
}

func (s *grpcImpl) GetUserPermissions(ctx context.Context, req *authv1.GetUserPermissionsRequest) (*authv1.PermissionsResponse, error) {
	perms, err := s.app.PermissionsFor(ctx, req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to resolve permissions")
	}
	return &authv1.PermissionsResponse{Codes: perms}, nil
}

func (s *grpcImpl) GetUser(ctx context.Context, req *authv1.GetUserRequest) (*authv1.User, error) {
	u, err := s.app.GetUser(ctx, req.GetOrganizationId(), req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.NotFound, "user not found")
	}
	return &authv1.User{
		Id:             u.ID,
		OrganizationId: u.OrganizationID,
		Email:          u.Email,
		FirstName:      u.FirstName,
		LastName:       u.LastName,
		Status:         string(u.Status),
	}, nil
}

// Start launches the gRPC server and returns a graceful stop function.
func Start(_ context.Context, d Deps) (StopFunc, error) {
	lis, err := net.Listen("tcp", d.Addr)
	if err != nil {
		return nil, err
	}
	srv := grpc.NewServer()
	authv1.RegisterAuthServiceServer(srv, &grpcImpl{app: d.Introspector})

	go func() {
		d.Logger.Info("gRPC server listening", "addr", d.Addr)
		if serveErr := srv.Serve(lis); serveErr != nil {
			d.Logger.Error("gRPC server stopped", "error", serveErr)
		}
	}()

	return func(context.Context) error {
		srv.GracefulStop()
		return nil
	}, nil
}
