package user

import "context"

// Service defines user service interface
type Service interface {
	// GetUserByID retrieves a user by ID
	GetUserByID(ctx context.Context, id uint) (*User, error)

	// GetUserByEmail retrieves a user by email
	GetUserByEmail(ctx context.Context, email string) (*User, error)

	// CreateUser creates a new user
	CreateUser(ctx context.Context, req *CreateUserDTO) (*User, error)

	// UpdateUser updates a user
	UpdateUser(ctx context.Context, id uint, req *UpdateUserDTO) (*User, error)

	// DeleteUser deletes a user
	DeleteUser(ctx context.Context, id uint) error

	// ListUsers lists all users
	ListUsers(ctx context.Context, page, pageSize int) ([]*User, int64, error)

	// ValidatePassword validates user password
	ValidatePassword(ctx context.Context, email, password string) (*User, error)
}
