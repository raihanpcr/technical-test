package admins

import (
	"context"
	"technical-test/internal/interfaces/dto"
)

type UserService interface {
	Register(ctx context.Context, req dto.RegisterAdminRequest) (*dto.AdminResponse, error)
	Login(ctx context.Context, req dto.LoginAdminRequest) (*dto.LoginResponse, error)
}