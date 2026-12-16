package gormsql

import (
	"errors"
	"fmt"
	"kekehaha/urlshortener/internal/lib/errrors"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

type RefreshToken struct {
	TokenID   uint      `gorm:"primaryKey;column:token_id"`
	UserID    uint      `gorm:"not null;index"`
	Token     string    `gorm:"type:varchar(512);unique;not null"`
	IPAddress string    `gorm:"type:varchar(45);not null"`
	CreatedAt time.Time `gorm:"not null"`
	ExpiredAt time.Time `gorm:"not null"`
	IsRevoked bool      `gorm:"default:false;not null;index:idx_revoked"`
	User      User      `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (RefreshToken) TableName() string {
	return "refreshToken"
}

func (s *Storage) SaveRefreshToken(userID int, token, ipAddress string, expTime time.Duration) (int, error) {
	const op = "gormsql.refresh_token.SaveRefreshToken"

	expiresAt := time.Now().Add(expTime * time.Minute)

	refreshToken := RefreshToken{
		UserID:    uint(userID),
		Token:     token,
		IPAddress: ipAddress,
		CreatedAt: time.Now(),
		ExpiredAt: expiresAt,
		IsRevoked: false,
	}

	err := s.DB.Create(&refreshToken).Error
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) {
			if mysqlErr.Number == 1062 && strings.Contains(mysqlErr.Message, "refreshToken.uni_token_id_token") {
				return 0, fmt.Errorf("%s: %w", op, errrors.ErrRefreshTokenExists)
			}
		}
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return int(refreshToken.TokenID), nil
}

func (s *Storage) GetRefreshToken(userID int, token string) (*RefreshToken, error) {
	const op = "gormsql.refresh_token.GetToken"

	var refreshToken RefreshToken

	result := s.DB.Where(&RefreshToken{UserID: uint(userID), Token: token}).First(&refreshToken)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("%s: %w", op, errrors.ErrRefreshTokenNotFound)
	} else if err := result.Error; err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &refreshToken, nil
}

func (s *Storage) RevokeRefreshTokens(userID int) error {
	const op = "gormsql.refresh_token.RevokeRefreshTokens"

	result := s.DB.Model(&RefreshToken{}).Where("user_id = ? AND is_revoked = false", userID).Update("is_revoked", true)
	if err := result.Error; err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("%s: %w", op, errrors.ErrRefreshTokenNotFound)
	}

	return nil
}

func (s *Storage) RevokeRefreshToken(userID int, token string) error {
	const op = "gormsql.refresh_token.RevokeRefreshTokens"

	result := s.DB.Model(&RefreshToken{}).Where("user_id = ? AND token = ?", userID, token).Update("is_revoked", true)
	if err := result.Error; err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("%s: %w", op, errrors.ErrRefreshTokenNotFound)
	}

	return nil
}
