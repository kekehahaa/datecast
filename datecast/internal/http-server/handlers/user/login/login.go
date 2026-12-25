
package login

import (
	"errors"
	constantans "kekehaha/urlshortener/internal/http-server/handlers"
	"kekehaha/urlshortener/internal/lib/api/authjwt"
	"kekehaha/urlshortener/internal/lib/api/crypt"
	"kekehaha/urlshortener/internal/lib/api/logger/sl"
	"kekehaha/urlshortener/internal/lib/api/response"
	"kekehaha/urlshortener/internal/lib/errrors"
	"kekehaha/urlshortener/internal/storage/gormsql"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
	"golang.org/x/crypto/bcrypt"
)

var validate = validator.New()

type Request struct {
	Username string `json:"username" validate:"required,min=8,max=255" example:"username123"`
	Password string `json:"password" validate:"required,min=8,max=255" format:"password"`
}

//go:generate mockery
type UserGetter interface {
	GetUser(username string) (*gormsql.User, error)
}

//go:generate mockery
type TokenGetter interface {
	GetRefreshToken(userID int, token string) (*gormsql.RefreshToken, error)
	SaveRefreshToken(userID int, token, ipAddress string, expTime time.Duration) (int, error)
}

// @Summary Login
// @Description Authenticate and return access and refresh tokens.
// @Tags user
// @Accept json
// @Produce json
// @Param request body login.Request true "Login data"
// @Success 200 {object} map[string]interface{} "access_token, token_type, expires_in"
// @Header 200 {string} Set-Cookie "refresh_token=<JWT_TOKEN>; Path=/; HttpOnly; Secure; SameSite=Strict; Expires=<дата>"
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 422 {object} response.Response
// @Failure 500 {object} response.Response
// @Failure 429 {object} response.Response
// @Router /user/login [post]
func New(log *slog.Logger, userGetter UserGetter, tokenGetter TokenGetter, accessTokenTTL, refreshTokenTTL time.Duration, jwtSecretKey []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.user.login.New"

		log := log.With(slog.String("op", op), slog.String("request_id", middleware.GetReqID(r.Context())))

		var req Request

		err := render.DecodeJSON(r.Body, &req)
		if err != nil {
			log.Error("failed to decode request", sl.Err(err))

			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.Error("failed to decode request"))

			return
		}

		if err := validate.Struct(req); err != nil {
			validateErr := err.(validator.ValidationErrors)

			log.Error("invalid request validation", sl.Err(err))

			render.Status(r, http.StatusUnprocessableEntity)
			render.JSON(w, r, response.ValidationError(validateErr))

			return
		}

		user, err := userGetter.GetUser(req.Username)
		if err != nil {
			if errors.Is(err, errrors.ErrUserNotFound) {
				log.Error("username not found", slog.String("username", req.Username))

				render.Status(r, http.StatusNotFound)
				render.JSON(w, r, response.Error("login or password invalid"))

				return
			}
			log.Error("failed to login user", sl.Err(err))

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to login user try later"))

			return
		}

		if err := crypt.CompareHashString(string(user.HashedPassword), req.Password); err != nil {
			if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
				log.Error("Not compared user password", sl.Err(err))

				render.Status(r, http.StatusNotFound)
				render.JSON(w, r, response.Error("login or password invalid"))

				return
			}
			log.Error("failed to log in user", sl.Err(err))

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to login try later"))

			return
		}

		accessToken, err := authjwt.GenerateAccessToken(int(user.ID), "user", jwtSecretKey, accessTokenTTL)
		if err != nil {
			log.Error("failed to generate accessToken", sl.Err(err))

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to issue token"))

			return
		}

		refreshToken, err := authjwt.GenerateRefreshToken(int(user.ID), jwtSecretKey, refreshTokenTTL)
		if err != nil {
			log.Error("failed to generate refreshToken", sl.Err(err))

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to issue token"))

			return
		}

		_, err = tokenGetter.SaveRefreshToken(int(user.ID), refreshToken, r.RemoteAddr, refreshTokenTTL)
		if err != nil {
			if errors.Is(err, errrors.ErrRefreshTokenExists) {
				log.Error("refresh token already exists")

				render.Status(r, http.StatusInternalServerError)
				render.JSON(w, r, response.Error("failed to issue token"))

				return
			}
			log.Error("failed to save refresh token", sl.Err(err))

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to issue token"))

			return
		}

		log.Info("user log in", slog.String("user", req.Username))

		responseOK(w, r, accessToken, refreshToken)
	}
}

func responseOK(w http.ResponseWriter, r *http.Request, accessToken, refreshToken string) {
	cookie := &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Expires:  time.Now().Add(constantans.RefreshExpTime),
		HttpOnly: true,
		Secure:   true,
		Path:     "/",
		SameSite: http.SameSiteStrictMode,
	}

	http.SetCookie(w, cookie)

	w.Header().Set("Content-Type", "application/json")
	render.JSON(w, r, map[string]interface{}{
		"access_token": accessToken,
		"token_type":   "Bearer",
		"expires_in":   time.Now().Add(constantans.AccessExpTime),
	})
}
