
package weather

import (
	"errors"
	"fmt"
	"math"
	"time"
)

var (
	ErrCity = errors.New("город не найден")
	ErrDate = errors.New("прогноз доступен на сегодня и следующие 15 дней по времени города")
)

// Day uses local clock hours. A missing measurement must never score as good weather.
type Day struct {
	City     string
	Timezone *time.Location
	Hours    [24]*Hour
}

type Hour struct {
	Temperature   float64 `json:"temperature"`
	FeelsLike     float64 `json:"feels_like"`
	Humidity      int     `json:"humidity"`
	Wind          float64 `json:"wind_speed_ms"`
	Precipitation int     `json:"precipitation_probability"`
	Code          int     `json:"weather_code"`
}

func (h Hour) Description() string {
	switch h.Code {
	case 0:
		return "Ясно"
	case 1:
		return "Преимущественно ясно"
	case 2:
		return "Переменная облачность"
	case 3:
		return "Пасмурно"
	case 45, 48:
		return "Туман"
	case 51, 53, 55:
		return "Морось"
	case 56, 57:
		return "Ледяная морось"
	case 61, 63, 65:
		return "Дождь"
	case 66, 67:
		return "Ледяной дождь"
	case 71, 73, 75, 77, 85, 86:
		return "Снег"
	case 80, 81, 82:
		return "Ливень"
	case 95, 96, 99:
		return "Гроза"
	default:
		return "Неизвестный тип погоды"
	}
}

func (h Hour) hazardous() bool {
	switch h.Code {
	case 56, 57, 66, 67, 95, 96, 99:
		return true
	}
	return false
}

type Recommendation struct {
	Score   int      `json:"score"`
	Level   string   `json:"recommendation"`
	Message string   `json:"message"`
	Reasons []string `json:"reasons"`
}

func (h Hour) Recommend() Recommendation {
	if h.hazardous() {
		return Recommendation{0, "VERY_BAD", "Лучше отложить прогулку", []string{h.Description()}}
	}
	r := Recommendation{Score: 100, Reasons: []string{}}
	deduct := func(points int, reason string) {
		r.Score -= points
		r.Reasons = append(r.Reasons, reason)
	}
	switch {
	case h.FeelsLike < -10:
		deduct(40, "Сильный мороз")
	case h.FeelsLike < 5:
		deduct(25, "Низкая ощущаемая температура")
	case h.FeelsLike < 15:
		deduct(10, "Прохладно")
	case h.FeelsLike > 32:
		deduct(35, "Сильная жара")
	case h.FeelsLike > 25:
		deduct(15, "Жарко")
	}
	switch {
	case h.Precipitation >= 80:
		deduct(40, "Очень высокая вероятность осадков")
	case h.Precipitation >= 60:
		deduct(25, "Высокая вероятность осадков")
	case h.Precipitation >= 30:
		deduct(10, "Возможны осадки")
	}
	switch {
	case h.Wind > 12:
		deduct(30, "Очень сильный ветер")
	case h.Wind > 7:
		deduct(15, "Сильный ветер")
	case h.Wind >= 4:
		deduct(5, "Умеренный ветер")
	}
	if h.Humidity > 85 {
		deduct(5, "Высокая влажность")
	}

	r.Score = max(0, r.Score)
	switch {
	case r.Score >= 85:
		r.Level, r.Message = "EXCELLENT", "Отличная погода для прогулки"
	case r.Score >= 65:
		r.Level, r.Message = "GOOD", "Можно идти гулять"
	case r.Score >= 45:
		r.Level, r.Message = "ACCEPTABLE", "Лучше ограничить продолжительность прогулки"
	case r.Score >= 25:
		r.Level, r.Message = "BAD", "Лучше перенести прогулку"
	default:
		r.Level, r.Message = "VERY_BAD", "Лучше остаться дома"
	}
	return r
}

type Window struct {
	Start string `json:"start"`
	End   string `json:"end"`
	Score int    `json:"score"`
}

// BestTime compares unrounded sums, preferring the earliest window on ties.
func (d Day) BestTime(first, duration int) *Window {
	if first < 0 || duration < 1 || duration > len(d.Hours) {
		return nil
	}
	var scores [24]int
	sum, run, best, start := 0, 0, -1, 0
	for i := first; i < len(d.Hours); i++ {
		h := d.Hours[i]
		if h == nil || h.hazardous() {
			sum, run = 0, 0
			continue
		}
		scores[i] = h.Recommend().Score
		sum += scores[i]
		run++
		if run > duration {
			sum -= scores[i-duration]
		}
		if run >= duration && sum > best {
			best, start = sum, i-duration+1
		}
	}
	if best < 0 {
		return nil
	}
	return &Window{
		Start: fmt.Sprintf("%02d:00", start),
		End:   fmt.Sprintf("%02d:00", start+duration),
		Score: int(math.Round(float64(best) / float64(duration))),
	}
}
