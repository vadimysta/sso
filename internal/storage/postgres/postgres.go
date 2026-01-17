package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/vadimysta/sso/internal/domain"
	"github.com/vadimysta/sso/internal/lib/logger/sl"
	"github.com/vadimysta/sso/internal/storage"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Storage struct {
	db  *gorm.DB
	log *slog.Logger
}

// Config holds database connection details.
type Config struct {
	Host        string
	Port        string
	User        string
	Password    string
	DBName      string
	MaxOpen     int
	MaxIdle     int
	MaxLifetime time.Duration
}

// New creates a new PostgreSQL storage instance.
func New(ctx context.Context, log *slog.Logger, cfg Config) (*Storage, error) {
	const op = "storage.postgres.New"

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=Asia/Shanghai",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("%s: failed to connect to database: %w", op, err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("%s: failed to get generic database object: %w", op, err)
	}

	// Configure connection pooling
	sqlDB.SetMaxOpenConns(cfg.MaxOpen)
	sqlDB.SetMaxIdleConns(cfg.MaxIdle)
	sqlDB.SetConnMaxLifetime(cfg.MaxLifetime)

	log.Info("connected to PostgreSQL",
		slog.String("host", cfg.Host),
		slog.String("dbname", cfg.DBName))

	return &Storage{db: db, log: log}, nil
}

// SaveUser implements storage.UserSaver.
func (s *Storage) SaveUser(ctx context.Context, email string, passHash string) (uid int64, err error) {
	const op = "storage.postgres.SaveUser"
	log := s.log.With(slog.String("op", op), slog.String("email", email))

	user := domain.User{
		Email:    email,
		PassHash: passHash,
	}

	result := s.db.WithContext(ctx).Create(&user)
	if result.Error != nil {
		var pgErr *pgconn.PgError
		if errors.As(result.Error, &pgErr) && pgErr.Code == "23505" {
			log.Warn("user already exists", sl.Err(result.Error))
			return 0, fmt.Errorf("%s: %w", op, storage.ErrUserExists)
		}
		log.Error("failed to save user", sl.Err(result.Error))
		return 0, fmt.Errorf("%s: failed to save user: %w", op, result.Error)
	}

	log.Info("user saved", slog.Int64("user_id", user.ID))
	return user.ID, nil
}

// User implements storage.UserProvider.
func (s *Storage) User(ctx context.Context, email string) (domain.User, error) {
	const op = "storage.postgres.User"
	log := s.log.With(slog.String("op", op), slog.String("email", email))

	var user domain.User
	result := s.db.WithContext(ctx).Where("email = ?", email).First(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			log.Warn("user not found")
			return domain.User{}, fmt.Errorf("%s: %w", op, storage.ErrUserNotFound)
		}
		log.Error("failed to get user", sl.Err(result.Error))
		return domain.User{}, fmt.Errorf("%s: failed to get user: %w", op, result.Error)
	}

	log.Info("user found", slog.Int64("user_id", user.ID))
	return user, nil
}

// IsAdmin implements storage.UserProvider.
func (s *Storage) IsAdmin(ctx context.Context, uid int64) (bool, error) {
	const op = "storage.postgres.IsAdmin"
	log := s.log.With(slog.String("op", op), slog.Int64("user_id", uid))

	var user domain.User
	result := s.db.WithContext(ctx).First(&user, uid)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			log.Warn("user not found")
			return false, fmt.Errorf("%s: %w", op, storage.ErrUserNotFound)
		}
		log.Error("failed to get user", sl.Err(result.Error))
		return false, fmt.Errorf("%s: failed to get user: %w", op, result.Error)
	}

	log.Info("checked IsAdmin", slog.Bool("is_admin", user.IsAdmin))
	return user.IsAdmin, nil
}
