
package weather

type Outfit struct {
	FeelsLike   float64  `json:"feels_like"`
	Clothing    []string `json:"clothing"`
	Accessories []string `json:"accessories"`
	Umbrella    bool     `json:"umbrella_required"`
	Warning     string   `json:"warning,omitempty"`
}

func (h Hour) Outfit() Outfit {
	o := Outfit{FeelsLike: h.FeelsLike, Accessories: []string{}}
	switch {
	case h.FeelsLike < 0:
		o.Clothing = []string{"Зимняя куртка", "Тёплый свитер", "Зимняя обувь"}
		o.Accessories = []string{"Шапка", "Перчатки", "Шарф"}
	case h.FeelsLike < 10:
		o.Clothing = []string{"Тёплая куртка", "Свитер", "Закрытая обувь"}
	case h.FeelsLike < 18:
		o.Clothing = []string{"Лёгкая куртка", "Брюки", "Кроссовки"}
	case h.FeelsLike < 26:
		o.Clothing = []string{"Футболка", "Лёгкие брюки", "Кроссовки"}
	default:
		o.Clothing = []string{"Лёгкая футболка", "Шорты"}
		o.Accessories = append(o.Accessories, "Головной убор")
	}
	if h.hazardous() {
		o.Warning = h.Description() + ". Лучше перенести прогулку"
		return o
	}
	if h.Wind > 7 {
		o.Clothing = append(o.Clothing, "Ветрозащитный верхний слой")
	}
	snow := h.Code >= 71 && h.Code <= 77 || h.Code == 85 || h.Code == 86
	rain := h.Code >= 51 && h.Code <= 65 || h.Code >= 80 && h.Code <= 82
	if snow || rain || h.Precipitation >= 30 {
		o.Clothing = append(o.Clothing, "Непромокаемая обувь")
		if !snow && (rain || h.Temperature > 0) {
			if h.Wind > 7 {
				o.Clothing = append(o.Clothing, "Дождевик")
			} else {
				o.Umbrella = true
				o.Accessories = append(o.Accessories, "Зонт")
			}
		}
	}
	return o
}
