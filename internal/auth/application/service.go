package application

import (
	"context"
	"time"

	"github.com/banggibima/gin-clean-boilerplate/internal/user/domain"
	"github.com/banggibima/gin-clean-boilerplate/pkg/errors"
	"github.com/banggibima/gin-clean-boilerplate/pkg/utils"
	"github.com/google/uuid"
)

type AuthService struct {
	userRepository domain.UserRepository
}

func NewAuthService(userRepository domain.UserRepository) *AuthService {
	return &AuthService{
		userRepository: userRepository,
	}
}

func (s *AuthService) Register(
	ctx context.Context,
	data RegisterDTO,
) (*RegisterResponseDTO, error) {
	existingUser, err := s.userRepository.FindByEmail(
		ctx,
		data.Email,
	)
	if err != nil {
		return nil, err
	}

	if existingUser != nil {
		return nil, errors.Conflict("Email already exists")
	}

	password, err := utils.HashPassword(data.Password)
	if err != nil {
		return nil, err
	}

	now := time.Now()

	user := &domain.User{
		ID:        uuid.NewString(),
		Name:      data.Name,
		Email:     data.Email,
		Password:  password,
		CreatedAt: now,
		UpdatedAt: now,
	}

	createdUser, err := s.userRepository.Create(
		ctx,
		user,
	)
	if err != nil {
		return nil, err
	}

	return &RegisterResponseDTO{
		ID:        createdUser.ID,
		Name:      createdUser.Name,
		Email:     createdUser.Email,
		CreatedAt: createdUser.CreatedAt,
		UpdatedAt: createdUser.UpdatedAt,
	}, nil
}

func (s *AuthService) Login(
	ctx context.Context,
	data LoginDTO,
) (*LoginResponseDTO, error) {
	user, err := s.userRepository.FindByEmail(ctx, data.Email)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.Unauthorized("Invalid credentials")
	}

	if err := utils.VerifyPassword(data.Password, user.Password); err != nil {
		return nil, errors.Unauthorized("Invalid credentials")
	}

	accessToken, err := utils.SignToken(
		user.ID,
		user.Email,
	)
	if err != nil {
		return nil, err
	}

	return &LoginResponseDTO{
		AccessToken: accessToken,
	}, nil
}
