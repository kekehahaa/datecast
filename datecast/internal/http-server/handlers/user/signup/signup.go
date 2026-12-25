
package signup

import (
	"errors"
	constantans "kekehaha/urlshortener/internal/http-server/handlers"
	"kekehaha/urlshortener/internal/lib/api/authjwt"
	"kekehaha/urlshortener/internal/lib/api/crypt"
	"kekehaha/urlshortener/internal/lib/api/logger/sl"
	"kekehaha/urlshortener/internal/lib/api/response"
	"kekehaha/urlshortener/internal/lib/errrors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

type Request struct {
	Email    string `json:"email" validate:"required,email" example:"user@google.com"`
	Username string `json:"username" validate:"required,min=8,max=255" example:"username123"`
	Password string `json:"password" validate:"required,min=8,max=255" format:"password"`
}

type UserSaver interface {
	SaveUser(email, username string, hashedPassword []byte) (int, error)
	DeleteUserID(userID int) error
}

type TokenSaver interface {
	SaveRefreshToken(userID int, token, ipAddress string, expTime time.Duration) (int, error)
}

// New godoc
// @Summary      User registration
// @Description  Create new user in system
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        request body signup.Request true "Data for registration"
// @Success      201 {object} map[string]interface{} "access_token, token_type, expires_in"
// @Header 201 {string} Set-Cookie "refresh_token; HttpOnly; Secure; SameSite=Strict"
// @Failure      400 {object} response.Response
// @Failure      409 {object} response.Response
// @Failure      422 {object} response.Response
// @Failure      500 {object} response.Response
// @Failure 429 {object} response.Response
// @Router       /user/signup [post]
func New(log *slog.Logger, userSaver UserSaver, tokenSaver TokenSaver, accessTokenTTL, refreshTokenTTL time.Duration, jwtSecretKey []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.user.signup.New"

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

		hashedPassword, err := crypt.HashString(req.Password, 12)
		if err != nil {
			log.Error("invalid hashed password", sl.Err(err))

			render.Status(r, http.StatusUnprocessableEntity)
			render.JSON(w, r, response.Error("failed to register user"))

			return
		}

		userID, err := userSaver.SaveUser(req.Email, req.Username, hashedPassword)
		if err != nil {
			if errors.Is(err, errrors.ErrUsernameExists) {
				log.Error("username already exists", slog.String("username", req.Username))

				render.Status(r, http.StatusConflict)
				render.JSON(w, r, response.Error("username already exists"))

				return
			} else if errors.Is(err, errrors.ErrEmailExists) {
				log.Error("email already exists", slog.String("email", req.Email))

				render.Status(r, http.StatusConflict)
				render.JSON(w, r, response.Error("email already exists"))

				return
			}
			log.Error("failed to add user", sl.Err(err))

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to register user"))

			return
		}

		accessToken, err := authjwt.GenerateAccessToken(userID, "user", jwtSecretKey, accessTokenTTL)
		if err != nil {
			log.Error("failed to generate accessToken", sl.Err(err))

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to issue token"))

			return
		}

		refreshToken, err := authjwt.GenerateRefreshToken(userID, jwtSecretKey, refreshTokenTTL)
		if err != nil {
			log.Error("failed to generate refreshToken", sl.Err(err))

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to issue token"))

			return
		}

		_, err = tokenSaver.SaveRefreshToken(userID, refreshToken, r.RemoteAddr, refreshTokenTTL)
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

		log.Info("user created", slog.String("user", req.Username), slog.String("email", req.Email))

		render.Status(r, http.StatusCreated)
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
