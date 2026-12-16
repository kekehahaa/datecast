package auth

import (
	"context"
	"errors"
	"kekehaha/urlshortener/internal/lib/api/authjwt"
	"kekehaha/urlshortener/internal/lib/api/contextkeys"
	"kekehaha/urlshortener/internal/lib/api/headers"
	"kekehaha/urlshortener/internal/lib/api/logger/sl"
	"kekehaha/urlshortener/internal/lib/api/response"
	"kekehaha/urlshortener/internal/lib/errrors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/render"
)

type TokenBlackList interface {
	IsAccessTokenBlackListed(ctx context.Context, token string) (bool, error)
}

type TokenRevoke interface {
	RevokeRefreshTokens(userID int) error
}

func New(log *slog.Logger, redisStorage TokenBlackList, mysqlStorage TokenRevoke, jwtSecretKey []byte) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			const op = "middleware.auth.New"

			log = log.With(slog.String("op", op), slog.String("request_id", middleware.GetReqID(r.Context())))

			clientIP, _ := headers.GetIP(r)

			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				log.Error("authorization header is null", slog.String("ip-address", clientIP))

				render.Status(r, http.StatusUnauthorized)
				render.JSON(w, r, response.Error("failed to get authorization token header"))

				return
			}

			if !strings.HasPrefix(authHeader, "Bearer ") {
				log.Error("authorization header not Bearer", slog.String("authorization", authHeader))

				render.Status(r, http.StatusUnauthorized)
				render.JSON(w, r, response.Error("failed to get Bearer authorization token header"))

				return
			}

			accessToken := strings.TrimPrefix(authHeader, "Bearer ")

			claims, err := authjwt.ValidateAccessToken(accessToken, jwtSecretKey)
			if err != nil {
				log.Error("token not validate", slog.String("token", accessToken))

				render.Status(r, http.StatusUnauthorized)
				render.JSON(w, r, response.Error("failed to get validated token"))

				return
			}

			isNotAccess, err := redisStorage.IsAccessTokenBlackListed(r.Context(), accessToken)
			if err != nil {
				log.Error("failed to check token in redis", slog.String("token", accessToken), slog.String("ip-address", clientIP), sl.Err(err))

				http.Redirect(w, r, "https://localhost:4001/user/login", http.StatusSeeOther)

				return
			}

			if isNotAccess {
				log.Error("token is blacklisted", slog.String("token", accessToken), slog.String("ip-address", clientIP))

				err := mysqlStorage.RevokeRefreshTokens(claims.UserID)
				if err != nil {
					if errors.Is(err, errrors.ErrRefreshTokenNotFound) {
						log.Info("no refresh tokens to revoke", slog.Int("user_id", claims.UserID), sl.Err(err))

						return
					}

					log.Error("failed to revoke all user refresh tokens", slog.Int("user_id", claims.UserID), sl.Err(err))

					return
				}

				log.Info("all user refresh tokens revoked", slog.Int("user_id", claims.UserID))

				http.Redirect(w, r, "https://localhost:4001/user/login", http.StatusSeeOther)

				return
			}

			log.Info("token validated")

			ctx := context.WithValue(r.Context(), contextkeys.UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, contextkeys.UserRoleKey, claims.Role)
			r = r.WithContext(ctx)

			next.ServeHTTP(w, r)
		})
	}
}
