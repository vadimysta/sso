package auth

import (
	"context"
)

// Auth is an interface for managing user authentication.
type Auth interface {
	// Login authenticates a user and returns a session token.
	Login(ctx context.Context, email string, password string, appID int) (token string, err error)

	// Register creates a new user and returns the user ID.
	Register(ctx context.Context, email string, password string) (userID int64, err error)
	
	// IsAdmin checks if a user has administrative privileges.
	IsAdmin(ctx context.Context, userID int64) (isAdmin bool, err error)

	// Logout logs out a user.
	Logout(ctx context.Context, token string) (err error)
}
