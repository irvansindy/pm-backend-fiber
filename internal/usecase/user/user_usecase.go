package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/irvansindy/pm-backend-fiber/internal/domain/user"
	"github.com/irvansindy/pm-backend-fiber/internal/shared/response"
)

// UserUsecase implements user.Service interface
type UserUsecase struct {
	repo user.Repository
}

// NewUserUsecase creates a new user usecase
func NewUserUsecase(repo user.Repository) user.Service {
	return &UserUsecase{repo: repo}
}

// GetUserByID retrieves a user by ID
func (u *UserUsecase) GetUserByID(ctx context.Context, id uint) (*user.User, error) {
	return u.repo.GetByID(ctx, id)
}

// GetUserByEmail retrieves a user by email
func (u *UserUsecase) GetUserByEmail(ctx context.Context, email string) (*user.User, error) {
	return u.repo.GetByEmail(ctx, email)
}

// CreateUser creates a new user
func (u *UserUsecase) CreateUser(ctx context.Context, req *user.CreateUserDTO) (*user.User, error) {
	// Check if email exists
	exists, err := u.repo.IsEmailExists(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, response.NewConflictError("email already registered")
	}

	// Hash password
	hashedPassword := u.hashPassword(req.Password)

	// Create user
	newUser := &user.User{
		Name:      req.Name,
		Email:     req.Email,
		Password:  hashedPassword,
		Role:      req.Role,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := u.repo.Create(ctx, newUser); err != nil {
		return nil, err
	}

	return newUser, nil
}

// UpdateUser updates a user
func (u *UserUsecase) UpdateUser(ctx context.Context, id uint, req *user.UpdateUserDTO) (*user.User, error) {
	// Get existing user
	existingUser, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Update fields
	if req.Name != "" {
		existingUser.Name = req.Name
	}
	if req.Role != "" {
		existingUser.Role = req.Role
	}
	existingUser.UpdatedAt = time.Now()

	// Update in repository
	if err := u.repo.Update(ctx, existingUser); err != nil {
		return nil, err
	}

	return existingUser, nil
}

// DeleteUser deletes a user
func (u *UserUsecase) DeleteUser(ctx context.Context, id uint) error {
	return u.repo.Delete(ctx, id)
}

// ListUsers lists all users
func (u *UserUsecase) ListUsers(ctx context.Context, page, pageSize int) ([]*user.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	return u.repo.List(ctx, page, pageSize)
}

// ValidatePassword validates user password
func (u *UserUsecase) ValidatePassword(ctx context.Context, email, password string) (*user.User, error) {
	foundUser, err := u.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, response.NewAuthenticationError("invalid email or password")
	}

	if !foundUser.IsActive {
		return nil, response.NewAuthenticationError("user account is inactive")
	}

	// Compare hashed password
	hashedPassword := u.hashPassword(password)
	if foundUser.Password != hashedPassword {
		return nil, response.NewAuthenticationError("invalid email or password")
	}

	return foundUser, nil
}

// Helper methods

// hashPassword hashes a password using SHA256
func (u *UserUsecase) hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}
