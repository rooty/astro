package geo

import (
	"fmt"
	"strings"
)

// City represents a city with its geographic coordinates and IANA timezone.
type City struct {
	Name     string  `json:"name"`
	NameEn   string  `json:"name_en"`
	Country  string  `json:"country"`
	Lat      float64 `json:"lat"`
	Lon      float64 `json:"lon"`
	Timezone string  `json:"timezone"`
}

var cities = []City{
	{Name: "Москва", NameEn: "Moscow", Country: "Россия", Lat: 55.7558, Lon: 37.6173, Timezone: "Europe/Moscow"},
	{Name: "Санкт-Петербург", NameEn: "Saint Petersburg", Country: "Россия", Lat: 59.9343, Lon: 30.3351, Timezone: "Europe/Moscow"},
	{Name: "Новосибирск", NameEn: "Novosibirsk", Country: "Россия", Lat: 55.0084, Lon: 82.9357, Timezone: "Asia/Novosibirsk"},
	{Name: "Екатеринбург", NameEn: "Yekaterinburg", Country: "Россия", Lat: 56.8389, Lon: 60.6057, Timezone: "Asia/Yekaterinburg"},
	{Name: "Казань", NameEn: "Kazan", Country: "Россия", Lat: 55.7961, Lon: 49.1064, Timezone: "Europe/Moscow"},
	{Name: "Нижний Новгород", NameEn: "Nizhny Novgorod", Country: "Россия", Lat: 56.3269, Lon: 44.0059, Timezone: "Europe/Moscow"},
	{Name: "Челябинск", NameEn: "Chelyabinsk", Country: "Россия", Lat: 55.1644, Lon: 61.4368, Timezone: "Asia/Yekaterinburg"},
	{Name: "Самара", NameEn: "Samara", Country: "Россия", Lat: 53.1959, Lon: 50.1002, Timezone: "Europe/Samara"},
	{Name: "Омск", NameEn: "Omsk", Country: "Россия", Lat: 54.9885, Lon: 73.3242, Timezone: "Asia/Omsk"},
	{Name: "Ростов-на-Дону", NameEn: "Rostov-on-Don", Country: "Россия", Lat: 47.2357, Lon: 39.7015, Timezone: "Europe/Moscow"},
	{Name: "Уфа", NameEn: "Ufa", Country: "Россия", Lat: 54.7388, Lon: 55.9721, Timezone: "Asia/Yekaterinburg"},
	{Name: "Красноярск", NameEn: "Krasnoyarsk", Country: "Россия", Lat: 56.0153, Lon: 92.8932, Timezone: "Asia/Krasnoyarsk"},
	{Name: "Воронеж", NameEn: "Voronezh", Country: "Россия", Lat: 51.6755, Lon: 39.2089, Timezone: "Europe/Moscow"},
	{Name: "Пермь", NameEn: "Perm", Country: "Россия", Lat: 58.0105, Lon: 56.2502, Timezone: "Asia/Yekaterinburg"},
	{Name: "Волгоград", NameEn: "Volgograd", Country: "Россия", Lat: 48.7080, Lon: 44.5133, Timezone: "Europe/Volgograd"},
	{Name: "Краснодар", NameEn: "Krasnodar", Country: "Россия", Lat: 45.0355, Lon: 38.9753, Timezone: "Europe/Moscow"},
	{Name: "Сочи", NameEn: "Sochi", Country: "Россия", Lat: 43.5855, Lon: 39.7231, Timezone: "Europe/Moscow"},
	{Name: "Владивосток", NameEn: "Vladivostok", Country: "Россия", Lat: 43.1155, Lon: 131.8855, Timezone: "Asia/Vladivostok"},
	{Name: "Калининград", NameEn: "Kaliningrad", Country: "Россия", Lat: 54.7104, Lon: 20.4522, Timezone: "Europe/Kaliningrad"},
	{Name: "Иркутск", NameEn: "Irkutsk", Country: "Россия", Lat: 52.2869, Lon: 104.3050, Timezone: "Asia/Irkutsk"},
	{Name: "Киев", NameEn: "Kyiv", Country: "Украина", Lat: 50.4501, Lon: 30.5234, Timezone: "Europe/Kyiv"},
	{Name: "Харьков", NameEn: "Kharkiv", Country: "Украина", Lat: 49.9935, Lon: 36.2304, Timezone: "Europe/Kyiv"},
	{Name: "Одесса", NameEn: "Odesa", Country: "Украина", Lat: 46.4825, Lon: 30.7233, Timezone: "Europe/Kyiv"},
	{Name: "Львов", NameEn: "Lviv", Country: "Украина", Lat: 49.8397, Lon: 24.0297, Timezone: "Europe/Kyiv"},
	{Name: "Днепр", NameEn: "Dnipro", Country: "Украина", Lat: 48.4647, Lon: 35.0462, Timezone: "Europe/Kyiv"},
	{Name: "Минск", NameEn: "Minsk", Country: "Беларусь", Lat: 53.9006, Lon: 27.5590, Timezone: "Europe/Minsk"},
	{Name: "Алматы", NameEn: "Almaty", Country: "Казахстан", Lat: 43.2220, Lon: 76.8512, Timezone: "Asia/Almaty"},
	{Name: "Астана", NameEn: "Astana", Country: "Казахстан", Lat: 51.1694, Lon: 71.4491, Timezone: "Asia/Almaty"},
	{Name: "Ташкент", NameEn: "Tashkent", Country: "Узбекистан", Lat: 41.2995, Lon: 69.2401, Timezone: "Asia/Tashkent"},
	{Name: "Тбилиси", NameEn: "Tbilisi", Country: "Грузия", Lat: 41.7151, Lon: 44.8271, Timezone: "Asia/Tbilisi"},
	{Name: "Ереван", NameEn: "Yerevan", Country: "Армения", Lat: 40.1792, Lon: 44.4991, Timezone: "Asia/Yerevan"},
	{Name: "Баку", NameEn: "Baku", Country: "Азербайджан", Lat: 40.4093, Lon: 49.8671, Timezone: "Asia/Baku"},
	{Name: "Рига", NameEn: "Riga", Country: "Латвия", Lat: 56.9496, Lon: 24.1052, Timezone: "Europe/Riga"},
	{Name: "Вильнюс", NameEn: "Vilnius", Country: "Литва", Lat: 54.6872, Lon: 25.2797, Timezone: "Europe/Vilnius"},
	{Name: "Таллин", NameEn: "Tallinn", Country: "Эстония", Lat: 59.4370, Lon: 24.7536, Timezone: "Europe/Tallinn"},
	{Name: "Варшава", NameEn: "Warsaw", Country: "Польша", Lat: 52.2297, Lon: 21.0122, Timezone: "Europe/Warsaw"},
	{Name: "Прага", NameEn: "Prague", Country: "Чехия", Lat: 50.0755, Lon: 14.4378, Timezone: "Europe/Prague"},
	{Name: "Берлин", NameEn: "Berlin", Country: "Германия", Lat: 52.5200, Lon: 13.4050, Timezone: "Europe/Berlin"},
	{Name: "Мюнхен", NameEn: "Munich", Country: "Германия", Lat: 48.1351, Lon: 11.5820, Timezone: "Europe/Berlin"},
	{Name: "Вена", NameEn: "Vienna", Country: "Австрия", Lat: 48.2082, Lon: 16.3738, Timezone: "Europe/Vienna"},
	{Name: "Париж", NameEn: "Paris", Country: "Франция", Lat: 48.8566, Lon: 2.3522, Timezone: "Europe/Paris"},
	{Name: "Лондон", NameEn: "London", Country: "Великобритания", Lat: 51.5074, Lon: -0.1278, Timezone: "Europe/London"},
	{Name: "Мадрид", NameEn: "Madrid", Country: "Испания", Lat: 40.4168, Lon: -3.7038, Timezone: "Europe/Madrid"},
	{Name: "Рим", NameEn: "Rome", Country: "Италия", Lat: 41.9028, Lon: 12.4964, Timezone: "Europe/Rome"},
	{Name: "Амстердам", NameEn: "Amsterdam", Country: "Нидерланды", Lat: 52.3676, Lon: 4.9041, Timezone: "Europe/Amsterdam"},
	{Name: "Стамбул", NameEn: "Istanbul", Country: "Турция", Lat: 41.0082, Lon: 28.9784, Timezone: "Europe/Istanbul"},
	{Name: "Тель-Авив", NameEn: "Tel Aviv", Country: "Израиль", Lat: 32.0853, Lon: 34.7818, Timezone: "Asia/Jerusalem"},
	{Name: "Дубай", NameEn: "Dubai", Country: "ОАЭ", Lat: 25.2048, Lon: 55.2708, Timezone: "Asia/Dubai"},
	{Name: "Нью-Йорк", NameEn: "New York", Country: "США", Lat: 40.7128, Lon: -74.0060, Timezone: "America/New_York"},
	{Name: "Лос-Анджелес", NameEn: "Los Angeles", Country: "США", Lat: 34.0522, Lon: -118.2437, Timezone: "America/Los_Angeles"},
	{Name: "Чикаго", NameEn: "Chicago", Country: "США", Lat: 41.8781, Lon: -87.6298, Timezone: "America/Chicago"},
	{Name: "Торонто", NameEn: "Toronto", Country: "Канада", Lat: 43.6532, Lon: -79.3832, Timezone: "America/Toronto"},
	{Name: "Токио", NameEn: "Tokyo", Country: "Япония", Lat: 35.6762, Lon: 139.6503, Timezone: "Asia/Tokyo"},
	{Name: "Сеул", NameEn: "Seoul", Country: "Южная Корея", Lat: 37.5665, Lon: 126.9780, Timezone: "Asia/Seoul"},
	{Name: "Пекин", NameEn: "Beijing", Country: "Китай", Lat: 39.9042, Lon: 116.4074, Timezone: "Asia/Shanghai"},
	{Name: "Бангкок", NameEn: "Bangkok", Country: "Таиланд", Lat: 13.7563, Lon: 100.5018, Timezone: "Asia/Bangkok"},
	{Name: "Сингапур", NameEn: "Singapore", Country: "Сингапур", Lat: 1.3521, Lon: 103.8198, Timezone: "Asia/Singapore"},
	{Name: "Котовск", NameEn: "Kotovsk", Country: "Россия", Lat: 52.5858, Lon: 41.5022, Timezone: "Europe/Moscow"},
	{Name: "Орёл", NameEn: "Orel", Country: "Россия", Lat: 52.9651, Lon: 36.0785, Timezone: "Europe/Moscow"},
	{Name: "Королёв", NameEn: "Korolev", Country: "Россия", Lat: 55.9162, Lon: 37.8545, Timezone: "Europe/Moscow"},
	{Name: "Белгород", NameEn: "Belgorod", Country: "Россия", Lat: 50.5997, Lon: 36.5983, Timezone: "Europe/Moscow"},
	{Name: "Тула", NameEn: "Tula", Country: "Россия", Lat: 54.1931, Lon: 37.6173, Timezone: "Europe/Moscow"},
	{Name: "Ярославль", NameEn: "Yaroslavl", Country: "Россия", Lat: 57.6261, Lon: 39.8845, Timezone: "Europe/Moscow"},
	{Name: "Рязань", NameEn: "Ryazan", Country: "Россия", Lat: 54.6269, Lon: 39.6916, Timezone: "Europe/Moscow"},
	{Name: "Тверь", NameEn: "Tver", Country: "Россия", Lat: 56.8587, Lon: 35.9176, Timezone: "Europe/Moscow"},
	{Name: "Саратов", NameEn: "Saratov", Country: "Россия", Lat: 51.5336, Lon: 46.0343, Timezone: "Europe/Saratov"},
	{Name: "Тюмень", NameEn: "Tyumen", Country: "Россия", Lat: 57.1522, Lon: 65.5272, Timezone: "Asia/Yekaterinburg"},
	{Name: "Барнаул", NameEn: "Barnaul", Country: "Россия", Lat: 53.3474, Lon: 83.7784, Timezone: "Asia/Barnaul"},
	{Name: "Томск", NameEn: "Tomsk", Country: "Россия", Lat: 56.4846, Lon: 84.9482, Timezone: "Asia/Tomsk"},
	{Name: "Кемерово", NameEn: "Kemerovo", Country: "Россия", Lat: 55.3547, Lon: 86.0873, Timezone: "Asia/Novokuznetsk"},
	{Name: "Ульяновск", NameEn: "Ulyanovsk", Country: "Россия", Lat: 54.3142, Lon: 48.4031, Timezone: "Europe/Ulyanovsk"},
	{Name: "Ижевск", NameEn: "Izhevsk", Country: "Россия", Lat: 56.8526, Lon: 53.2045, Timezone: "Europe/Samara"},
	{Name: "Оренбург", NameEn: "Orenburg", Country: "Россия", Lat: 51.7682, Lon: 55.0969, Timezone: "Asia/Yekaterinburg"},
	{Name: "Пенза", NameEn: "Penza", Country: "Россия", Lat: 53.1951, Lon: 45.0183, Timezone: "Europe/Moscow"},
	{Name: "Липецк", NameEn: "Lipetsk", Country: "Россия", Lat: 52.6088, Lon: 39.5992, Timezone: "Europe/Moscow"},
	{Name: "Киров", NameEn: "Kirov", Country: "Россия", Lat: 58.6036, Lon: 49.6680, Timezone: "Europe/Moscow"},
	{Name: "Сургут", NameEn: "Surgut", Country: "Россия", Lat: 61.2500, Lon: 73.4167, Timezone: "Asia/Yekaterinburg"},
	{Name: "Дублин", NameEn: "Dublin", Country: "Ирландия", Lat: 53.3498, Lon: -6.2603, Timezone: "Europe/Dublin"},
	{Name: "Лиссабон", NameEn: "Lisbon", Country: "Португалия", Lat: 38.7223, Lon: -9.1393, Timezone: "Europe/Lisbon"},
	{Name: "Цюрих", NameEn: "Zurich", Country: "Швейцария", Lat: 47.3769, Lon: 8.5417, Timezone: "Europe/Zurich"},
	{Name: "Стокгольм", NameEn: "Stockholm", Country: "Швеция", Lat: 59.3293, Lon: 18.0686, Timezone: "Europe/Stockholm"},
	{Name: "Хельсинки", NameEn: "Helsinki", Country: "Финляндия", Lat: 60.1699, Lon: 24.9384, Timezone: "Europe/Helsinki"},
	{Name: "Афины", NameEn: "Athens", Country: "Греция", Lat: 37.9838, Lon: 23.7275, Timezone: "Europe/Athens"},
	{Name: "Белград", NameEn: "Belgrade", Country: "Сербия", Lat: 44.7866, Lon: 20.4489, Timezone: "Europe/Belgrade"},
	{Name: "Будапешт", NameEn: "Budapest", Country: "Венгрия", Lat: 47.4979, Lon: 19.0402, Timezone: "Europe/Budapest"},
	{Name: "Дели", NameEn: "Delhi", Country: "Индия", Lat: 28.6139, Lon: 77.2090, Timezone: "Asia/Kolkata"},
	{Name: "Сидней", NameEn: "Sydney", Country: "Австралия", Lat: -33.8688, Lon: 151.2093, Timezone: "Australia/Sydney"},
}

// TimezoneOption represents a selectable timezone in the UI.
type TimezoneOption struct {
	ID    string
	Label string
}

// Timezones returns common selectable timezones (UTC, IANA zones from cities, and fixed UTC offsets).
func Timezones() []TimezoneOption {
	fixed := []TimezoneOption{
		{ID: "Europe/Moscow", Label: "Москва / СПб (Europe/Moscow)"},
		{ID: "Europe/Kaliningrad", Label: "Калининград (Europe/Kaliningrad)"},
		{ID: "Europe/Samara", Label: "Самара (Europe/Samara)"},
		{ID: "Asia/Yekaterinburg", Label: "Екатеринбург / Уфа (Asia/Yekaterinburg)"},
		{ID: "Asia/Omsk", Label: "Омск (Asia/Omsk)"},
		{ID: "Asia/Novosibirsk", Label: "Новосибирск (Asia/Novosibirsk)"},
		{ID: "Asia/Krasnoyarsk", Label: "Красноярск (Asia/Krasnoyarsk)"},
		{ID: "Asia/Irkutsk", Label: "Иркутск (Asia/Irkutsk)"},
		{ID: "Asia/Vladivostok", Label: "Владивосток (Asia/Vladivostok)"},
		{ID: "Europe/Kyiv", Label: "Киев / Львов (Europe/Kyiv)"},
		{ID: "Europe/Minsk", Label: "Минск (Europe/Minsk)"},
		{ID: "Asia/Almaty", Label: "Алматы / Астана (Asia/Almaty)"},
		{ID: "Asia/Tashkent", Label: "Ташкент (Asia/Tashkent)"},
		{ID: "Asia/Tbilisi", Label: "Тбилиси (Asia/Tbilisi)"},
		{ID: "Asia/Yerevan", Label: "Ереван (Asia/Yerevan)"},
		{ID: "Asia/Baku", Label: "Баку (Asia/Baku)"},
		{ID: "Europe/Warsaw", Label: "Варшава (Europe/Warsaw)"},
		{ID: "Europe/Berlin", Label: "Берлин / Мюнхен (Europe/Berlin)"},
		{ID: "Europe/Prague", Label: "Прага (Europe/Prague)"},
		{ID: "Europe/Vienna", Label: "Вена (Europe/Vienna)"},
		{ID: "Europe/Paris", Label: "Париж (Europe/Paris)"},
		{ID: "Europe/London", Label: "Лондон (Europe/London)"},
		{ID: "Europe/Istanbul", Label: "Стамбул (Europe/Istanbul)"},
		{ID: "Asia/Jerusalem", Label: "Тель-Авив (Asia/Jerusalem)"},
		{ID: "Asia/Dubai", Label: "Дубай (Asia/Dubai)"},
		{ID: "America/New_York", Label: "Нью-Йорк (America/New_York)"},
		{ID: "America/Los_Angeles", Label: "Лос-Анджелес (America/Los_Angeles)"},
		{ID: "Asia/Tokyo", Label: "Токио (Asia/Tokyo)"},
		{ID: "UTC", Label: "UTC (Всемирное время)"},
	}

	seen := make(map[string]bool, len(fixed))
	for _, f := range fixed {
		seen[f.ID] = true
	}
	for _, c := range cities {
		if c.Timezone != "" && !seen[c.Timezone] {
			seen[c.Timezone] = true
			fixed = append(fixed, TimezoneOption{ID: c.Timezone, Label: c.Name + " (" + c.Timezone + ")"})
		}
	}
	for offset := -11; offset <= 12; offset++ {
		if offset == 0 {
			continue
		}
		sign := "+"
		if offset < 0 {
			sign = ""
		}
		id := fmt.Sprintf("UTC%s%d", sign, offset)
		fixed = append(fixed, TimezoneOption{ID: id, Label: id})
	}
	return fixed
}

func normalizeQuery(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	return strings.ReplaceAll(s, "ё", "е")
}

// Search returns cities matching query by Russian/English name or country (supports ё≈е).
// Prefix matches are ranked ahead of substring matches.
func Search(query string, limit int) []City {
	if limit <= 0 {
		limit = 10
	}
	q := normalizeQuery(query)
	if q == "" {
		if len(cities) < limit {
			limit = len(cities)
		}
		out := make([]City, limit)
		copy(out, cities[:limit])
		return out
	}

	var prefixMatches, subMatches []City
	for _, c := range cities {
		nameRu := normalizeQuery(c.Name)
		nameEn := normalizeQuery(c.NameEn)
		country := normalizeQuery(c.Country)

		if strings.HasPrefix(nameRu, q) || strings.HasPrefix(nameEn, q) {
			prefixMatches = append(prefixMatches, c)
		} else if strings.Contains(nameRu, q) || strings.Contains(nameEn, q) || strings.Contains(country, q) {
			subMatches = append(subMatches, c)
		}
	}

	out := make([]City, 0, limit)
	for _, c := range prefixMatches {
		if len(out) >= limit {
			return out
		}
		out = append(out, c)
	}
	for _, c := range subMatches {
		if len(out) >= limit {
			return out
		}
		out = append(out, c)
	}
	return out
}

// AllCities returns a copy of all built-in cities with coordinates and timezones.
func AllCities() []City {
	out := make([]City, len(cities))
	copy(out, cities)
	return out
}
