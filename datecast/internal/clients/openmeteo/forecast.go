
package openmeteo

import (
	"encoding/json"
	"errors"
	"time"

	"kekehaha/urlshortener/internal/services/weather"
)

type hourly struct {
	Time          []string   `json:"time"`
	Temperature   []*float64 `json:"temperature_2m"`
	FeelsLike     []*float64 `json:"apparent_temperature"`
	Humidity      []*int     `json:"relative_humidity_2m"`
	Wind          []*float64 `json:"wind_speed_10m"`
	Precipitation []*int     `json:"precipitation_probability"`
	Code          []*int     `json:"weather_code"`
}

func decodeDay(data []byte, city string, loc *time.Location, date string) (weather.Day, error) {
	var result struct {
		Hourly hourly `json:"hourly"`
	}
	day := weather.Day{City: city, Timezone: loc}
	if err := json.Unmarshal(data, &result); err != nil {
		return day, err
	}
	v := result.Hourly
	n := len(v.Time)
	if n == 0 || n != len(v.Temperature) || n != len(v.FeelsLike) || n != len(v.Humidity) || n != len(v.Wind) || n != len(v.Precipitation) || n != len(v.Code) {
		return day, errors.New("inconsistent hourly forecast")
	}
	valid := false
	for i, stamp := range v.Time {
		t, err := time.ParseInLocation("2006-01-02T15:04", stamp, loc)
		if err != nil || t.Minute() != 0 || len(stamp) != 16 || stamp[:10] != date {
			return day, errors.New("invalid hourly timestamp")
		}
		// Local times can be absent on the day the clocks move forward.
		if t.Format("2006-01-02T15:04") != stamp {
			continue
		}
		if v.Temperature[i] == nil || v.FeelsLike[i] == nil || v.Humidity[i] == nil || v.Wind[i] == nil || v.Precipitation[i] == nil || v.Code[i] == nil {
			continue
		}
		h := weather.Hour{
			Temperature: *v.Temperature[i], FeelsLike: *v.FeelsLike[i], Humidity: *v.Humidity[i],
			Wind: *v.Wind[i], Precipitation: *v.Precipitation[i], Code: *v.Code[i],
		}
		if h.Humidity < 0 || h.Humidity > 100 || h.Precipitation < 0 || h.Precipitation > 100 || h.Wind < 0 {
			return day, errors.New("invalid hourly measurement")
		}
		day.Hours[t.Hour()] = &h
		valid = true
	}
	if !valid {
		return day, errors.New("no complete hourly forecast")
	}
	return day, nil
}
