
package gormsql

import (
	"errors"
	"fmt"
	"kekehaha/urlshortener/internal/lib/errrors"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Email          string `gorm:"type:varchar(255);not null;unique" validate:"required,email"`
	Username       string `gorm:"type:varchar(255);not null;unique" validate:"required,min=8,max=255"`
	HashedPassword []byte `gorm:"type:varchar(255);not null" validate:"required,min=8,max=255"`
	Role           string `gorm:"type:varchar(255);not null"`
}

func (User) TableName() string {
	return "user"
}

func (s *Storage) SaveUser(email, username string, hashedPassword []byte) (int, error) {
	const op = "gormsql.user.SaveUser"

	user := User{
		Email:          email,
		Username:       username,
		HashedPassword: hashedPassword,
		Role:           "user",
	}

	err := s.DB.Create(&user).Error
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "uni_user_username":
				return 0, fmt.Errorf("%s: %w", op, errrors.ErrUsernameExists)
			case "uni_user_email":
				return 0, fmt.Errorf("%s: %w", op, errrors.ErrEmailExists)
			}
		}
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) {
			if mysqlErr.Number == 1062 && strings.Contains(mysqlErr.Message, "user.uni_user_username") {
				return 0, fmt.Errorf("%s: %w", op, errrors.ErrUsernameExists)
			} else if mysqlErr.Number == 1062 && strings.Contains(mysqlErr.Message, "user.uni_user_email") {
				return 0, fmt.Errorf("%s: %w", op, errrors.ErrEmailExists)
			}
		}
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return int(user.ID), nil
}

func (s *Storage) GetUser(username string) (*User, error) {
	const op = "gormsql.user.GetUserID"

	var user User

	result := s.DB.Where("username = ?", username).First(&user)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("%s: %w", op, errrors.ErrUserNotFound)
	} else if err := result.Error; err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &user, nil
}

func (s *Storage) DeleteUserID(userID int) error {
	const op = "gormsql.user.DeleteUserID"

	result := s.DB.Exec("DELETE FROM user WHERE id = ?", userID)
	if err := result.Error; err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("%s: %w", op, errrors.ErrUserNotFound)
	}

	return nil
}

func (s *Storage) SaveUserWithToken(email, username string, hashedPassword []byte, token, ipAddress string, expTime time.Duration) (int, int, error) {
	const op = "gormsql.user.SaveUserWithToken"

	user := User{
		Email:          email,
		Username:       username,
		HashedPassword: hashedPassword,
		Role:           "user",
	}

	tx := s.DB.Begin()
	if tx.Error != nil {
		return 0, 0, fmt.Errorf("%s: failed to begin transaction: %w", op, tx.Error)
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	if err := tx.Create(&user).Error; err != nil {
		tx.Rollback()

		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) {
			if mysqlErr.Number == 1062 {
				if strings.Contains(mysqlErr.Message, "user.uni_user_username") {
					return 0, 0, fmt.Errorf("%s: %w", op, errrors.ErrUsernameExists)
				} else if strings.Contains(mysqlErr.Message, "user.uni_user_email") {
					return 0, 0, fmt.Errorf("%s: %w", op, errrors.ErrEmailExists)
				}
			}
		}
		return 0, 0, fmt.Errorf("%s: failed to create user: %w", op, err)
	}

	expiresAt := time.Now().Add(expTime)

	refreshToken := RefreshToken{
		UserID:    user.ID,
		Token:     token,
		IPAddress: ipAddress,
		CreatedAt: time.Now(),
		ExpiredAt: expiresAt,
		IsRevoked: false,
	}

	if err := tx.Create(&refreshToken).Error; err != nil {
		tx.Rollback()

		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) {
			if mysqlErr.Number == 1062 && strings.Contains(mysqlErr.Message, "refreshToken.uni_token_id_token") {
				return 0, 0, fmt.Errorf("%s: %w", op, errrors.ErrRefreshTokenExists)
			}
		}
		return 0, 0, fmt.Errorf("%s: failed to create refresh token: %w", op, err)
	}

	if err := tx.Commit().Error; err != nil {
		return 0, 0, fmt.Errorf("%s: failed to commit transaction: %w", op, err)
	}

	return int(user.ID), int(refreshToken.TokenID), nil
}
