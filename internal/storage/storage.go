package storage

import (
	"context"
	"errors"

	"github.com/vadimysta/sso/internal/domain"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrUserExists   = errors.New("user already exists")
)

type UserSaver interface {
	SaveUser(ctx context.Context, email string, passHash string) (uid int64, err error)
}

type UserProvider interface {
	User(ctx context.Context, email string) (domain.User, error)
	IsAdmin(ctx context.Context, uid int64) (bool, error)
}

// Storage is an interface that combines UserSaver and UserProvider.
// We can also add other entities here, like AppProvider.
type Storage interface {
	UserSaver
	UserProvider
}
