package services

import (
	"context"
	"fmt"

	"base/repositories"
	"base/structs"
)


type userService struct {
	userRepo repositories.UserRepositoryInterface
}


func NewUserService(userRepo repositories.UserRepositoryInterface) UserService {
	return &userService{
		userRepo: userRepo,
	}
}


func (s *userService) CreateUser(ctx context.Context, req *structs.CreateUserRequest) (*structs.User, error) {

	existing, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing user: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}

	user := &structs.User{
		Email:      req.Email,
		Name:       req.Name,
		Phone:      req.Phone,
		TelegramID: req.TelegramID,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}


func (s *userService) GetUser(ctx context.Context, id string) (*structs.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return user, nil
}


func (s *userService) GetUserByEmail(ctx context.Context, email string) (*structs.User, error) {
	return s.userRepo.GetByEmail(ctx, email)
}


func (s *userService) UpdateUser(ctx context.Context, id string, req *structs.UpdateUserRequest) (*structs.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.TelegramID != "" {
		user.TelegramID = req.TelegramID
	}

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return user, nil
}


func (s *userService) DeleteUser(ctx context.Context, id string) error {
	return s.userRepo.Delete(ctx, id)
}


func (s *userService) GetOrCreateUserByEmail(ctx context.Context, email, name string) (*structs.User, error) {

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}


	if user != nil {
		return user, nil
	}


	user = &structs.User{
		Email: email,
		Name:  name,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}
