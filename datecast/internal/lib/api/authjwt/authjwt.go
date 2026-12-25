
package authjwt

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt"
)

type AccessPayload struct {
	UserID int    `json:"user_id"`
	Role   string `json:"role"`
	jwt.StandardClaims
}

type RefreshPayload struct {
	UserID int `json:"user_id"`
	jwt.StandardClaims
}

func GenerateAccessToken(userID int, role string, jwtSecretKey []byte, expTime time.Duration) (string, error) {
	const op = "authjwt.GenerateAccessToken"

	expiresAt := time.Now().Add(expTime)

	claims := jwt.NewWithClaims(jwt.SigningMethodHS256,
		&AccessPayload{
			UserID: userID,
			Role:   role,
			StandardClaims: jwt.StandardClaims{
				ExpiresAt: expiresAt.Unix(),
			},
		})

	signedToken, err := claims.SignedString(jwtSecretKey)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return signedToken, nil
}

func GenerateRefreshToken(userID int, jwtSecretKey []byte, expTime time.Duration) (string, error) {
	const op = "authjwt.GenerateRefreshToken"

	expiresAt := time.Now().Add(expTime)

	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	claims := &RefreshPayload{
		UserID: userID,
		StandardClaims: jwt.StandardClaims{
			Id:        hex.EncodeToString(id[:]),
			ExpiresAt: expiresAt.Unix(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(jwtSecretKey)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return signedToken, nil
}

func ValidateAccessToken(signedToken string, jwtSecretKey []byte) (*AccessPayload, error) {
	const op = "authjwt.ValidateAccessToken"

	claims := &AccessPayload{}

	token, err := jwt.ParseWithClaims(signedToken, claims, func(token *jwt.Token) (interface{}, error) {
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("%s: %w", op, errors.New("invalid signing method"))
		}
		return jwtSecretKey, nil
	})
	if err != nil {
		if err == jwt.ErrSignatureInvalid {
			return nil, fmt.Errorf("%s: %w", op, jwt.ErrSignatureInvalid)
		}

		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if !token.Valid || claims.Role == "" {
		return nil, fmt.Errorf("%s: %w", op, errors.New("invalid token"))
	}

	if claims.ExpiresAt < time.Now().Local().Unix() {
		return nil, fmt.Errorf("%s: %w", op, errors.New("token expired"))
	}

	return claims, nil
}

func ValidateRefreshToken(signedToken string, jwtSecretKey []byte) (*RefreshPayload, error) {
	const op = "authjwt.ValidateRefreshToken"

	claims := &RefreshPayload{}

	token, err := jwt.ParseWithClaims(signedToken, claims, func(token *jwt.Token) (interface{}, error) {
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("%s: invalid signing method", op)
		}
		return jwtSecretKey, nil
	})
	if err != nil {
		if err == jwt.ErrSignatureInvalid {
			return nil, fmt.Errorf("%s: %w", op, jwt.ErrSignatureInvalid)
		}

		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("%s: %w", op, errors.New("invalid token"))
	}

	if claims.ExpiresAt < time.Now().Local().Unix() {
		return nil, fmt.Errorf("%s: %w", op, errors.New("token expired"))
	}

	return claims, nil
}

func GetRefreshTokenClaims(signedToken string, jwtSecretKey []byte) (*RefreshPayload, error) {
	const op = "authjwt.GetRefreshTokenClaims"

	claims := &RefreshPayload{}

	_, err := jwt.ParseWithClaims(signedToken,
		claims, func(token *jwt.Token) (interface{}, error) {
			return jwtSecretKey, nil
		})
	if err != nil {
		if err == jwt.ErrSignatureInvalid {
			return nil, fmt.Errorf("%s: %w", op, jwt.ErrSignatureInvalid)
		}

		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return claims, nil
}
