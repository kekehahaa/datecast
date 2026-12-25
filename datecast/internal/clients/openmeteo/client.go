
package openmeteo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"kekehaha/urlshortener/internal/services/weather"

	"github.com/prometheus/client_golang/prometheus"
)

const (
	geocodingURL = "https://geocoding-api.open-meteo.com/v1/search"
	forecastURL  = "https://api.open-meteo.com/v1/forecast"
)

type Cache interface {
	GetWeather(context.Context, string) ([]byte, error)
	SetWeather(context.Context, string, []byte, time.Duration) error
}

type Client struct {
	http           *http.Client
	cache          Cache
	log            *slog.Logger
	requests, hits prometheus.Counter
}

func New(log *slog.Logger, cache Cache, reg prometheus.Registerer, client *http.Client) *Client {
	c := &Client{
		http:     client,
		cache:    cache,
		log:      log,
		requests: prometheus.NewCounter(prometheus.CounterOpts{Name: "datecast_openmeteo_requests_total", Help: "Outgoing requests for geocoding and forecasts."}),
		hits:     prometheus.NewCounter(prometheus.CounterOpts{Name: "datecast_weather_cache_hits_total", Help: "Weather requests served from Redis, including geocoding."}),
	}
	reg.MustRegister(c.requests, c.hits)
	return c
}

type place struct {
	Name      string   `json:"name"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
	Timezone  string   `json:"timezone"`
	location  *time.Location
}

func decodePlace(data []byte) (place, error) {
	var geo struct {
		Results    []place  `json:"results"`
		Generation *float64 `json:"generationtime_ms"`
	}
	if err := json.Unmarshal(data, &geo); err != nil {
		return place{}, err
	}
	if len(geo.Results) == 0 {
		// Open-Meteo omits results for a search with no matches.
		if geo.Results == nil && geo.Generation == nil {
			return place{}, errors.New("invalid geocoding response")
		}
		return place{}, weather.ErrCity
	}
	p := geo.Results[0]
	if p.Name == "" || p.Latitude == nil || p.Longitude == nil || p.Timezone == "" {
		return place{}, errors.New("incomplete geocoding response")
	}
	loc, err := time.LoadLocation(p.Timezone)
	if err != nil {
		return place{}, err
	}
	p.location = loc
	return p, nil
}

func (c *Client) Day(ctx context.Context, city, date string) (weather.Day, error) {
	query := url.Values{"name": {city}, "count": {"1"}, "language": {"ru"}}
	p, err := fetch(ctx, c, "city:"+strings.ToLower(city), 24*time.Hour, geocodingURL, query, decodePlace)
	if err != nil {
		return weather.Day{}, err
	}

	now := time.Now().In(p.location)
	if date < now.Format(time.DateOnly) || date > now.AddDate(0, 0, 15).Format(time.DateOnly) {
		return weather.Day{}, weather.ErrDate
	}
	lat := strconv.FormatFloat(*p.Latitude, 'f', -1, 64)
	lon := strconv.FormatFloat(*p.Longitude, 'f', -1, 64)
	query = url.Values{
		"latitude": {lat}, "longitude": {lon}, "timezone": {p.Timezone},
		"start_date": {date}, "end_date": {date}, "wind_speed_unit": {"ms"},
		"hourly": {"temperature_2m,apparent_temperature,relative_humidity_2m,wind_speed_10m,precipitation_probability,weather_code"},
	}
	key := strings.Join([]string{"day", lat, lon, p.Timezone, date}, ":")
	return fetch(ctx, c, key, 15*time.Minute, forecastURL, query, func(data []byte) (weather.Day, error) {
		return decodeDay(data, p.Name, p.location, date)
	})
}

// Cache only decoded, validated responses. A cache outage still allows a live request.
func fetch[T any](ctx context.Context, c *Client, key string, ttl time.Duration, endpoint string, query url.Values, decode func([]byte) (T, error)) (T, error) {
	var zero T
	data, err := c.cache.GetWeather(ctx, key)
	if err != nil {
		c.log.Warn("weather cache read failed", "error", err)
	} else if len(data) > 0 {
		if result, err := decode(data); err == nil {
			c.hits.Inc()
			return result, nil
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return zero, err
	}
	c.requests.Inc()
	resp, err := c.http.Do(req)
	if err != nil {
		return zero, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return zero, fmt.Errorf("Open-Meteo HTTP %d", resp.StatusCode)
	}
	data, err = io.ReadAll(io.LimitReader(resp.Body, 128<<10))
	if err != nil {
		return zero, err
	}
	result, err := decode(data)
	if err != nil {
		return zero, err
	}
	if err := c.cache.SetWeather(ctx, key, data, ttl); err != nil {
		c.log.Warn("weather cache write failed", "error", err)
	}
	return result, nil
}
