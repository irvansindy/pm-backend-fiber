package user

import "context"

// Repository defines user repository interface
type Repository interface {
	// GetByID retrieves a user by ID
	GetByID(ctx context.Context, id uint) (*User, error)

	// GetByEmail retrieves a user by email
	GetByEmail(ctx context.Context, email string) (*User, error)

	// Create creates a new user
	Create(ctx context.Context, user *User) error

	// Update updates an existing user
	Update(ctx context.Context, user *User) error

	// Delete deletes a user by ID
	Delete(ctx context.Context, id uint) error

	// List retrieves all users with pagination
	List(ctx context.Context, page, pageSize int) ([]*User, int64, error)

	// IsEmailExists checks if email already exists
	IsEmailExists(ctx context.Context, email string) (bool, error)
}
