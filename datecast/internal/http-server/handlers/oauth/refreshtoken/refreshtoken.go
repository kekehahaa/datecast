package refreshtoken

import (
	"context"
	"errors"
	"kekehaha/urlshortener/internal/lib/api/contextkeys"
	"kekehaha/urlshortener/internal/lib/api/headers"
	"kekehaha/urlshortener/internal/lib/api/logger/sl"
	"kekehaha/urlshortener/internal/lib/api/response"
	"kekehaha/urlshortener/internal/lib/errrors"
	"kekehaha/urlshortener/internal/storage/gormsql"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/render"
)

type RefreshTokenCruds interface {
	SaveRefreshToken(userID int, token, ipAddress string, expAt time.Duration) (int, error)
	GetRefreshToken(userID int, token string) (*gormsql.RefreshToken, error)
	RevokeRefreshTokens(userID int) error
	RevokeRefreshToken(userID int, token string) error
}

type RefreshTokenRedis interface {
	SaveAccessTokenBlackList(ctx context.Context, token string, expTime time.Duration) error
}

func New(log *slog.Logger, mysqlStorage RefreshTokenCruds, redisStorage RefreshTokenRedis) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.oauth.refreshtoken.New"

		log = log.With(slog.String("op", op), slog.String("request_id", middleware.GetReqID(r.Context())))

		refreshToken, err := headers.GetCookieValue(r, "refresh_token")
		if err != nil {
			log.Error("failed to get refresh token from cookie", sl.Err(err))

			http.Redirect(w, r, "https://localhost:4001/user/login", http.StatusSeeOther)

			return
		}

		log.Info("got refresh token from cookie", slog.String("refresh_token", refreshToken))

		userID, ok := r.Context().Value(contextkeys.UserIDKey).(int)
		if !ok {
			log.Error("user_id not found in context")
			render.Status(r, http.StatusUnauthorized)
			render.JSON(w, r, response.Error("Unauthorized"))
			return
		}

		tokenDB, err := mysqlStorage.GetRefreshToken(userID, refreshToken)
		if err != nil {
			log.Error("failed to get refresh token from db", sl.Err(err))

			http.Redirect(w, r, "https://localhost:4001/user/login", http.StatusSeeOther)

			return
		}

		if time.Now().After(tokenDB.ExpiredAt) {
			log.Error("refresh token is expired", slog.Int("user_id", userID), slog.String("refresh_token", refreshToken))

			http.Redirect(w, r, "https://localhost:4001/user/login", http.StatusSeeOther)

			return

		}

		if tokenDB.IsRevoked {
			log.Error("refresh token is revoked", slog.Int("user_id", userID), slog.String("refresh_token", refreshToken))

			err := mysqlStorage.RevokeRefreshTokens(userID)
			if err != nil {
				if errors.Is(err, errrors.ErrRefreshTokenNotFound) {
					log.Error("no refresh tokens to revoke", slog.Int("user_id", userID), sl.Err(err))

					return
				}

				log.Error("failed to revoke all user refresh tokens", slog.Int("user_id", userID), sl.Err(err))
			}

			http.Redirect(w, r, "https://localhost:4001/user/login", http.StatusSeeOther)

			return
		}
	}
}
