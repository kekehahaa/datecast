
package weatherhandler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"kekehaha/urlshortener/internal/lib/api/response"
	"kekehaha/urlshortener/internal/services/weather"

	"github.com/go-chi/render"
)

type Provider interface {
	Day(ctx context.Context, city, date string) (weather.Day, error)
}

type Handler struct {
	log      *slog.Logger
	provider Provider
	now      func() time.Time
}

func New(log *slog.Logger, provider Provider, now func() time.Time) *Handler {
	return &Handler{log: log, provider: provider, now: now}
}

type Details struct {
	Status   string `json:"status" example:"OK"`
	City     string `json:"city"`
	Timezone string `json:"timezone"`
	Date     string `json:"date"`
	Time     string `json:"time,omitempty"`
	Source   string `json:"source" example:"https://open-meteo.com/"`
}

type ForecastResponse struct {
	Details
	weather.Hour
	Description string `json:"description"`
}

type RecommendationResponse struct {
	Details
	weather.Recommendation
}

type OutfitResponse struct {
	Details
	weather.Outfit
}

type BestTimeResponse struct {
	Details
	BestTime *weather.Window `json:"best_time"`
	Message  string          `json:"message"`
}

// @Summary Почасовой прогноз
// @Tags weather
// @Security BearerAuth
// @Produce json
// @Param city query string true "Город" example(Moscow)
// @Param date query string true "Местная дата YYYY-MM-DD, сегодня и следующие 15 дней"
// @Param time query string true "Местное время HH:MM, прогноз на начало часа" example(15:00)
// @Success 200 {object} ForecastResponse
// @Failure 400,401,404,422,429,500,502,504 {object} response.Response
// @Router /auth/weather/forecast [get]
func (h *Handler) Forecast(w http.ResponseWriter, r *http.Request) {
	details, hour := h.hour(w, r)
	if hour != nil {
		render.JSON(w, r, ForecastResponse{details, *hour, hour.Description()})
	}
}

// @Summary Стоит ли идти на прогулку
// @Tags weather
// @Security BearerAuth
// @Produce json
// @Param city query string true "Город" example(Moscow)
// @Param date query string true "Местная дата YYYY-MM-DD, сегодня и следующие 15 дней"
// @Param time query string true "Местное время HH:MM, прогноз на начало часа" example(15:00)
// @Success 200 {object} RecommendationResponse
// @Failure 400,401,404,422,429,500,502,504 {object} response.Response
// @Router /auth/weather/recommendation [get]
func (h *Handler) Recommendation(w http.ResponseWriter, r *http.Request) {
	details, hour := h.hour(w, r)
	if hour != nil {
		render.JSON(w, r, RecommendationResponse{details, hour.Recommend()})
	}
}

// @Summary Одежда для прогулки
// @Tags weather
// @Security BearerAuth
// @Produce json
// @Param city query string true "Город" example(Moscow)
// @Param date query string true "Местная дата YYYY-MM-DD, сегодня и следующие 15 дней"
// @Param time query string true "Местное время HH:MM, прогноз на начало часа" example(15:00)
// @Success 200 {object} OutfitResponse
// @Failure 400,401,404,422,429,500,502,504 {object} response.Response
// @Router /auth/weather/outfit [get]
func (h *Handler) Outfit(w http.ResponseWriter, r *http.Request) {
	details, hour := h.hour(w, r)
	if hour != nil {
		render.JSON(w, r, OutfitResponse{details, hour.Outfit()})
	}
}

// @Summary Лучший интервал для прогулки
// @Tags weather
// @Security BearerAuth
// @Produce json
// @Param city query string true "Город" example(Moscow)
// @Param date query string true "Местная дата YYYY-MM-DD, сегодня и следующие 15 дней"
// @Param duration query int true "Продолжительность в часах" minimum(1) maximum(24) example(2)
// @Success 200 {object} BestTimeResponse
// @Failure 400,401,404,422,429,500,502,504 {object} response.Response
// @Router /auth/weather/best-time [get]
func (h *Handler) BestTime(w http.ResponseWriter, r *http.Request) {
	duration, err := strconv.Atoi(r.URL.Query().Get("duration"))
	if err != nil || duration < 1 || duration > 24 {
		fail(w, r, http.StatusBadRequest, "duration должен быть целым числом от 1 до 24")
		return
	}
	details, day, ok := h.day(w, r)
	if !ok {
		return
	}
	first := 0
	now := h.now().In(day.Timezone)
	if details.Date == now.Format(time.DateOnly) {
		first = now.Hour()
		if now.Minute() != 0 || now.Second() != 0 || now.Nanosecond() != 0 {
			first++
		}
	}
	window := day.BestTime(first, duration)
	if window == nil {
		fail(w, r, http.StatusUnprocessableEntity, "Нет подходящего непрерывного интервала для прогулки")
		return
	}
	message := fmt.Sprintf("Лучшее время для прогулки с %s до %s", window.Start, window.End)
	render.JSON(w, r, BestTimeResponse{details, window, message})
}

func (h *Handler) hour(w http.ResponseWriter, r *http.Request) (Details, *weather.Hour) {
	value := r.URL.Query().Get("time")
	at, err := time.Parse("15:04", value)
	if err != nil || len(value) != 5 {
		fail(w, r, http.StatusBadRequest, "Требуется местное время в формате HH:MM")
		return Details{}, nil
	}
	details, day, ok := h.day(w, r)
	if !ok {
		return Details{}, nil
	}
	now := h.now().In(day.Timezone)
	if details.Date == now.Format(time.DateOnly) && at.Hour() < now.Hour() {
		fail(w, r, http.StatusBadRequest, "Выбранный час уже прошёл")
		return Details{}, nil
	}
	hour := day.Hours[at.Hour()]
	if hour == nil {
		fail(w, r, http.StatusUnprocessableEntity, "Нет прогноза на выбранный час")
		return Details{}, nil
	}
	details.Time = at.Format("15:00")
	return details, hour
}

func (h *Handler) day(w http.ResponseWriter, r *http.Request) (Details, weather.Day, bool) {
	q := r.URL.Query()
	city, date := strings.TrimSpace(q.Get("city")), q.Get("date")
	if n := utf8.RuneCountInString(city); n < 2 || n > 100 || !utf8.ValidString(city) || strings.IndexFunc(city, unicode.IsLetter) < 0 || strings.IndexFunc(city, unicode.IsControl) >= 0 {
		fail(w, r, http.StatusBadRequest, "Укажите название города длиной от 2 до 100 символов")
		return Details{}, weather.Day{}, false
	}
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		fail(w, r, http.StatusBadRequest, "Требуется дата в формате YYYY-MM-DD")
		return Details{}, weather.Day{}, false
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	day, err := h.provider.Day(ctx, city, date)
	if err != nil {
		switch {
		case errors.Is(err, weather.ErrCity):
			fail(w, r, http.StatusNotFound, weather.ErrCity.Error())
		case errors.Is(err, weather.ErrDate):
			fail(w, r, http.StatusBadRequest, weather.ErrDate.Error())
		case errors.Is(err, context.DeadlineExceeded):
			fail(w, r, http.StatusGatewayTimeout, "Превышено время ожидания Open-Meteo")
		default:
			h.log.Error("weather request failed", "error", err)
			fail(w, r, http.StatusBadGateway, "Не удалось получить прогноз Open-Meteo")
		}
		return Details{}, weather.Day{}, false
	}
	return Details{Status: response.StatusOK, City: day.City, Timezone: day.Timezone.String(), Date: date, Source: "https://open-meteo.com/"}, day, true
}

func fail(w http.ResponseWriter, r *http.Request, status int, message string) {
	render.Status(r, status)
	render.JSON(w, r, response.Error(message))
}
