package application

import (
	"context"
	"time"

	"github.com/banggibima/gin-clean-boilerplate/internal/user/domain"
	"github.com/banggibima/gin-clean-boilerplate/pkg/errors"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepository domain.UserRepository
}

func NewUserService(
	userRepository domain.UserRepository,
) *UserService {
	return &UserService{
		userRepository: userRepository,
	}
}

func (s *UserService) toResponse(
	user *domain.User,
) *UserResponseDTO {
	return &UserResponseDTO{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func (s *UserService) FindAll(
	ctx context.Context,
) ([]UserResponseDTO, error) {
	users, err := s.userRepository.FindAll(ctx)

	if err != nil {
		return nil, err
	}

	result := make([]UserResponseDTO, 0)

	for _, user := range users {
		result = append(
			result,
			*s.toResponse(&user),
		)
	}

	return result, nil
}

func (s *UserService) FindByID(
	ctx context.Context,
	id string,
) (*UserResponseDTO, error) {
	user, err := s.userRepository.FindByID(ctx, id)

	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.NotFound(
			"User not found",
		)
	}

	return s.toResponse(user), nil
}

func (s *UserService) Create(
	ctx context.Context,
	data CreateUserDTO,
) (*UserResponseDTO, error) {
	existingUser, err := s.userRepository.FindByEmail(
		ctx,
		data.Email,
	)

	if err != nil {
		return nil, err
	}

	if existingUser != nil {
		return nil, errors.Conflict(
			"Email already exists",
		)
	}

	password, err := bcrypt.GenerateFromPassword(
		[]byte(data.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return nil, errors.NewInfrastructureError(
			"Failed hash password",
		)
	}

	now := time.Now()

	user := &domain.User{
		ID:        uuid.NewString(),
		Name:      data.Name,
		Email:     data.Email,
		Password:  string(password),
		CreatedAt: now,
		UpdatedAt: now,
	}

	result, err := s.userRepository.Create(
		ctx,
		user,
	)

	if err != nil {
		return nil, err
	}

	return s.toResponse(result), nil
}

func (s *UserService) Update(
	ctx context.Context,
	id string,
	data UpdateUserDTO,
) (*UserResponseDTO, error) {
	user, err := s.userRepository.FindByID(
		ctx,
		id,
	)

	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.NotFound(
			"User not found",
		)
	}

	if data.Name != nil {
		user.Name = *data.Name
	}

	if data.Email != nil {
		user.Email = *data.Email
	}

	if data.Password != nil {
		password, err := bcrypt.GenerateFromPassword(
			[]byte(*data.Password),
			bcrypt.DefaultCost,
		)

		if err != nil {
			return nil, errors.NewInfrastructureError(
				"Failed hash password",
			)
		}

		user.Password = string(password)
	}

	user.UpdatedAt = time.Now()

	result, err := s.userRepository.Update(
		ctx,
		user,
	)

	if err != nil {
		return nil, err
	}

	return s.toResponse(result), nil
}

func (s *UserService) Delete(
	ctx context.Context,
	id string,
) error {
	return s.userRepository.Delete(ctx, id)
}
