
package tests

import (
	"slices"
	"testing"

	"kekehaha/urlshortener/internal/services/weather"
)

func TestRecommend(t *testing.T) {
	for _, tc := range []struct {
		h     weather.Hour
		score int
		level string
	}{
		{weather.Hour{FeelsLike: 15, Humidity: 85, Precipitation: 29, Wind: 3.9}, 100, "EXCELLENT"},
		{weather.Hour{FeelsLike: 25, Wind: 7, Precipitation: 30}, 85, "EXCELLENT"},
		{weather.Hour{FeelsLike: 5, Wind: 4, Precipitation: 59}, 75, "GOOD"},
		{weather.Hour{FeelsLike: -9, Wind: 4.2, Precipitation: 20}, 70, "GOOD"},
		{weather.Hour{FeelsLike: 32, Wind: 12, Humidity: 86}, 65, "GOOD"},
		{weather.Hour{FeelsLike: -10, Precipitation: 60, Humidity: 86}, 45, "ACCEPTABLE"},
		{weather.Hour{FeelsLike: 33, Precipitation: 79}, 40, "BAD"},
		{weather.Hour{FeelsLike: 0, Precipitation: 80, Wind: 8}, 20, "VERY_BAD"},
		{weather.Hour{FeelsLike: -11, Precipitation: 90, Wind: 13, Humidity: 90}, 0, "VERY_BAD"},
	} {
		got := tc.h.Recommend()
		if got.Score != tc.score || got.Level != tc.level || got.Message == "" || (got.Score < 100 && len(got.Reasons) == 0) {
			t.Errorf("%+v => %+v, want %d %s", tc.h, got, tc.score, tc.level)
		}
	}
}

func TestHazardsOverrideScoreAndBreakWindow(t *testing.T) {
	for _, code := range []int{56, 57, 66, 67, 95, 96, 99} {
		h := weather.Hour{FeelsLike: 20, Code: code}
		if r := h.Recommend(); r.Level != "VERY_BAD" || r.Score != 0 || h.Outfit().Warning == "" {
			t.Errorf("code %d: %+v", code, r)
		}
		var d weather.Day
		d.Hours[10], d.Hours[11], d.Hours[12] = &weather.Hour{}, &h, &weather.Hour{}
		if got := d.BestTime(0, 2); got != nil {
			t.Errorf("code %d: unsafe window %+v", code, got)
		}
	}
}

func TestBestTime(t *testing.T) {
	var day weather.Day
	day.Hours[10] = &weather.Hour{FeelsLike: -15}
	day.Hours[11] = &weather.Hour{FeelsLike: 18, Wind: 5}
	day.Hours[12] = &weather.Hour{FeelsLike: 18}
	day.Hours[13] = day.Hours[11]
	day.Hours[23] = day.Hours[12]
	for _, tc := range []struct {
		first, duration int
		want            weather.Window
	}{
		{0, 2, weather.Window{Start: "11:00", End: "13:00", Score: 98}},
		{12, 2, weather.Window{Start: "12:00", End: "14:00", Score: 98}},
		{13, 1, weather.Window{Start: "23:00", End: "24:00", Score: 100}},
	} {
		if got := day.BestTime(tc.first, tc.duration); got == nil || *got != tc.want {
			t.Errorf("got %+v, want %+v", got, tc.want)
		}
	}
	if day.BestTime(13, 2) != nil || day.BestTime(0, 0) != nil {
		t.Error("expected no continuous window")
	}
}

func TestOutfit(t *testing.T) {
	for _, tc := range []struct {
		h        weather.Hour
		item     string
		umbrella bool
	}{
		{weather.Hour{FeelsLike: -8, Code: 73, Precipitation: 90}, "Зимняя куртка", false},
		{weather.Hour{FeelsLike: 25, Code: 63}, "Зонт", true},
		{weather.Hour{FeelsLike: 17, Precipitation: 70, Temperature: 19, Wind: 9}, "Дождевик", false},
		{weather.Hour{FeelsLike: 28}, "Головной убор", false},
	} {
		got := tc.h.Outfit()
		if got.Umbrella != tc.umbrella || !(slices.Contains(got.Clothing, tc.item) || slices.Contains(got.Accessories, tc.item)) {
			t.Errorf("%+v => %+v", tc.h, got)
		}
	}
}
