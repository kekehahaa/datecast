
package tests

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	weatherhandler "kekehaha/urlshortener/internal/http-server/handlers/weather"
	"kekehaha/urlshortener/internal/services/weather"
)

type stubProvider struct {
	day   weather.Day
	err   error
	calls int
}

func (s *stubProvider) Day(_ context.Context, city, date string) (weather.Day, error) {
	s.calls++
	return s.day, s.err
}

func testHandler(s *stubProvider) *weatherhandler.Handler {
	now := func() time.Time { return time.Date(2026, 1, 1, 22, 30, 0, 0, time.UTC) }
	return weatherhandler.New(slog.New(slog.NewTextHandler(io.Discard, nil)), s, now)
}

func checkResponse(t *testing.T, f http.HandlerFunc, q string, status int) map[string]any {
	t.Helper()
	w := httptest.NewRecorder()
	f(w, httptest.NewRequest(http.MethodGet, "/?"+q, nil))
	var data map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil || w.Code != status {
		t.Fatalf("%s: got %d %s, want HTTP %d", q, w.Code, w.Body.String(), status)
	}
	if status != 200 && (data["status"] != "Error" || data["error"] == nil) {
		t.Fatalf("missing error in %v", data)
	}
	return data
}

func TestLocalWeather(t *testing.T) {
	s := &stubProvider{day: weather.Day{City: "Москва", Timezone: time.FixedZone("Europe/Moscow", 3*3600)}}
	h := testHandler(s)
	for i := 0; i <= 3; i++ {
		s.day.Hours[i] = &weather.Hour{FeelsLike: 20, Temperature: 22}
	}
	q := "city=Moscow&date=2026-01-02&"
	r := checkResponse(t, h.Forecast, q+"time=01:45", 200)
	if r["time"] != "01:00" || r["temperature"] != 22.0 || r["city"] != "Москва" || r["description"] != "Ясно" {
		t.Fatal(r)
	}
	if r = checkResponse(t, h.Recommendation, q+"time=01:00", 200); r["score"] != 100.0 || r["recommendation"] != "EXCELLENT" {
		t.Fatal(r)
	}
	if r = checkResponse(t, h.Outfit, q+"time=02:00", 200); r["umbrella_required"] != false || r["clothing"] == nil {
		t.Fatal(r)
	}
	r = checkResponse(t, h.BestTime, q+"duration=2", 200)
	if r["best_time"].(map[string]any)["start"] != "02:00" {
		t.Fatal(r)
	}
	checkResponse(t, h.BestTime, q+"duration=3", 422)
	checkResponse(t, h.Forecast, q+"time=00:00", 400)
	checkResponse(t, h.Forecast, q+"time=16:00", 422)
}

func TestBadInputDoesNotCallProvider(t *testing.T) {
	s := &stubProvider{}
	h := testHandler(s)
	for _, q := range []string{"date=2026-01-01&time=13:00", "city=123&date=2026-01-01&time=13:00", "city=Berlin&date=2026-02-29&time=14:00", "city=Berlin&date=2026-01-01&time=24:00", "city=Berlin&date=2026-01-01"} {
		checkResponse(t, h.Forecast, q, 400)
	}
	for _, v := range []string{"", "-1", "0", "25", "1.5"} {
		checkResponse(t, h.BestTime, "city=Berlin&date=2026-01-01&duration="+v, 400)
	}
	if s.calls != 0 {
		t.Fatal(s.calls)
	}
}

func TestProviderError(t *testing.T) {
	for err, status := range map[error]int{weather.ErrCity: 404, weather.ErrDate: 400, context.DeadlineExceeded: 504, errors.New("upstream failure"): 502} {
		h := testHandler(&stubProvider{err: err})
		checkResponse(t, h.Recommendation, "city=Berlin&date=2026-01-01&time=14:00", status)
	}
}
