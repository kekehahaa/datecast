
package tests

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"kekehaha/urlshortener/internal/clients/openmeteo"
	"kekehaha/urlshortener/internal/services/weather"

	"github.com/prometheus/client_golang/prometheus"
)

type memoryCache struct {
	data map[string][]byte
	ttls []time.Duration
}

func (m *memoryCache) GetWeather(_ context.Context, key string) ([]byte, error) {
	return m.data[key], nil
}
func (m *memoryCache) SetWeather(_ context.Context, key string, data []byte, ttl time.Duration) error {
	m.data[key] = data
	m.ttls = append(m.ttls, ttl)
	return nil
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

const geocoding = `{"results":[{"name":"Berlin","latitude":52.5,"longitude":13.4,"timezone":"Europe/Berlin"}]}`
const sample = `{"hourly":{
"time":["%[1]sT08:00","%[1]sT09:00"],
"temperature_2m":[5,7.5],"apparent_temperature":[null,6.1],"relative_humidity_2m":[85,74],
"precipitation_probability":[22,30],"wind_speed_10m":[0,3.8],"weather_code":[3,2]}}`

func TestDayAndCache(t *testing.T) {
	cache := &memoryCache{data: map[string][]byte{"city:berlin": []byte("bad cache")}}
	client := &http.Client{}
	c := openmeteo.New(slog.Default(), cache, prometheus.NewRegistry(), client)
	date := time.Now().UTC().AddDate(0, 0, 2).Format(time.DateOnly)
	calls := 0
	client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		calls++
		q := r.URL.Query()
		var body string
		switch r.URL.Host {
		case "geocoding-api.open-meteo.com":
			if q.Get("name") != "Berlin" || q.Get("count") != "1" {
				t.Fatal(q)
			}
			body = geocoding
		case "api.open-meteo.com":
			if q.Get("timezone") != "Europe/Berlin" || q.Get("wind_speed_unit") != "ms" || q.Get("latitude") != "52.5" || q.Get("longitude") != "13.4" || q.Get("start_date") != date || q.Get("end_date") != date {
				t.Fatal(q)
			}
			body = fmt.Sprintf(sample, date)
		default:
			t.Fatal(r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	for _, city := range []string{"Berlin", "BERLIN"} {
		day, err := c.Day(t.Context(), city, date)
		if err != nil {
			t.Fatal(err)
		}
		h := day.Hours[9]
		if day.City != "Berlin" || day.Hours[8] != nil || h == nil || h.Temperature != 7.5 || h.FeelsLike != 6.1 || h.Wind != 3.8 || h.Humidity != 74 || h.Precipitation != 30 || h.Code != 2 {
			t.Fatalf("invalid day %+v, hour %+v", day, h)
		}
	}
	for _, offset := range []int{-2, 17} {
		_, err := c.Day(t.Context(), "Berlin", time.Now().UTC().AddDate(0, 0, offset).Format(time.DateOnly))
		if !errors.Is(err, weather.ErrDate) {
			t.Fatal(err)
		}
	}
	if calls != 2 || len(cache.ttls) != 2 || cache.ttls[0] != 24*time.Hour || cache.ttls[1] != 15*time.Minute {
		t.Fatalf("%d requests, TTLs %v", calls, cache.ttls)
	}
}

func TestMalformedAndUnavailable(t *testing.T) {
	date := time.Now().UTC().AddDate(0, 0, 2).Format(time.DateOnly)
	request := func(geo, forecast string, status int) error {
		t.Helper()
		cache := &memoryCache{data: map[string][]byte{}}
		client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
			body := forecast
			if r.URL.Host == "geocoding-api.open-meteo.com" {
				body = geo
			}
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}
		c := openmeteo.New(slog.Default(), cache, prometheus.NewRegistry(), client)
		_, err := c.Day(t.Context(), "Berlin", date)
		for key := range cache.data {
			if status != 200 || strings.HasPrefix(key, "day:") {
				t.Fatalf("cached invalid response: %s", key)
			}
		}
		return err
	}
	body := fmt.Sprintf(sample, date)
	if err := request(`{"generationtime_ms":0.2}`, body, 200); !errors.Is(err, weather.ErrCity) {
		t.Fatal(err)
	}
	for _, data := range []string{`{"results":[{"name":"Berlin"}]}`, "null", "{"} {
		if err := request(data, body, 200); err == nil || errors.Is(err, weather.ErrCity) {
			t.Error(data)
		}
	}
	for _, data := range []string{"{}", strings.Replace(body, "[3,2]", "[3]", 1), strings.Replace(body, "6.1", "null", 1), strings.Replace(body, "74", "105", 1), strings.Replace(body, date, "2000-02-02", 1)} {
		if err := request(geocoding, data, 200); err == nil {
			t.Error(data)
		}
	}
	if err := request(geocoding, body, 503); err == nil {
		t.Fatal("expected upstream error")
	}
}
