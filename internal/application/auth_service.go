package application

import (
	"context"
	"fmt"
	"technical-test/internal/domain/admins"
	"technical-test/internal/interfaces/dto"
)

type authService struct {
	repo admins.AdminRepository
	hasher admins.PasswordHasher
	jwtManager admins.JWTManager
}

func NewAuthService(
	r admins.AdminRepository,
	h admins.PasswordHasher,
	j admins.JWTManager,
) admins.UserService {
	return &authService{repo: r, hasher: h, jwtManager: j}
}

func (s *authService) Register(ctx context.Context, req dto.RegisterAdminRequest) (*dto.AdminResponse, error){
	
	// Cek email sudah terdaftar
	_, err := s.repo.GetByEmail(req.Email)
	if err == nil{
		return nil, admins.ErrEmailExist
	}

	// Hash password
	hashPassword, err := s.hasher.Hash(req.Password)
	if err != nil{
		return nil, err
	}

	admin := admins.Admin{
		Name: req.Name,
		Email: req.Email,
		PasswordHash: hashPassword,
	}

	createAdmin, err := s.repo.Create(admin)
	if err != nil {
		return nil, err
	}

	return &dto.AdminResponse{
		Email: createAdmin.Email,
		Name: createAdmin.Name,
	}, nil
}
func (s *authService) Login(ctx context.Context, req dto.LoginAdminRequest) (*dto.LoginResponse, error){

	user, err := s.repo.GetByEmail(req.Email)
	if err != nil{
		return nil, admins.ErrUnauthorized
	}

	if !s.hasher.Check(req.Password, user.PasswordHash) {
		return nil, admins.ErrUnauthorized
	}

	token, err := s.jwtManager.GenerateToken(fmt.Sprintf("%d", user.ID), user.Email)
	if err != nil{
		return nil, err
	}

	return &dto.LoginResponse{
		Email: user.Email,
		Name: user.Name,
		Token: token,
	}, nil
}