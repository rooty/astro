package geo

import (
	"strings"
)

// City represents a city with its geographic coordinates.
type City struct {
	Name    string  `json:"name"`
	NameEn  string  `json:"name_en"`
	Country string  `json:"country"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
}

var cities = []City{
	{Name: "Москва", NameEn: "Moscow", Country: "Россия", Lat: 55.7558, Lon: 37.6173},
	{Name: "Санкт-Петербург", NameEn: "Saint Petersburg", Country: "Россия", Lat: 59.9343, Lon: 30.3351},
	{Name: "Новосибирск", NameEn: "Novosibirsk", Country: "Россия", Lat: 55.0084, Lon: 82.9357},
	{Name: "Екатеринбург", NameEn: "Yekaterinburg", Country: "Россия", Lat: 56.8389, Lon: 60.6057},
	{Name: "Казань", NameEn: "Kazan", Country: "Россия", Lat: 55.7961, Lon: 49.1064},
	{Name: "Нижний Новгород", NameEn: "Nizhny Novgorod", Country: "Россия", Lat: 56.3269, Lon: 44.0059},
	{Name: "Челябинск", NameEn: "Chelyabinsk", Country: "Россия", Lat: 55.1644, Lon: 61.4368},
	{Name: "Самара", NameEn: "Samara", Country: "Россия", Lat: 53.1959, Lon: 50.1002},
	{Name: "Омск", NameEn: "Omsk", Country: "Россия", Lat: 54.9885, Lon: 73.3242},
	{Name: "Ростов-на-Дону", NameEn: "Rostov-on-Don", Country: "Россия", Lat: 47.2357, Lon: 39.7015},
	{Name: "Уфа", NameEn: "Ufa", Country: "Россия", Lat: 54.7388, Lon: 55.9721},
	{Name: "Красноярск", NameEn: "Krasnoyarsk", Country: "Россия", Lat: 56.0153, Lon: 92.8932},
	{Name: "Воронеж", NameEn: "Voronezh", Country: "Россия", Lat: 51.6755, Lon: 39.2089},
	{Name: "Пермь", NameEn: "Perm", Country: "Россия", Lat: 58.0105, Lon: 56.2502},
	{Name: "Волгоград", NameEn: "Volgograd", Country: "Россия", Lat: 48.7080, Lon: 44.5133},
	{Name: "Краснодар", NameEn: "Krasnodar", Country: "Россия", Lat: 45.0355, Lon: 38.9753},
	{Name: "Сочи", NameEn: "Sochi", Country: "Россия", Lat: 43.5855, Lon: 39.7231},
	{Name: "Владивосток", NameEn: "Vladivostok", Country: "Россия", Lat: 43.1155, Lon: 131.8855},
	{Name: "Калининград", NameEn: "Kaliningrad", Country: "Россия", Lat: 54.7104, Lon: 20.4522},
	{Name: "Иркутск", NameEn: "Irkutsk", Country: "Россия", Lat: 52.2869, Lon: 104.3050},
	{Name: "Киев", NameEn: "Kyiv", Country: "Украина", Lat: 50.4501, Lon: 30.5234},
	{Name: "Харьков", NameEn: "Kharkiv", Country: "Украина", Lat: 49.9935, Lon: 36.2304},
	{Name: "Одесса", NameEn: "Odesa", Country: "Украина", Lat: 46.4825, Lon: 30.7233},
	{Name: "Львов", NameEn: "Lviv", Country: "Украина", Lat: 49.8397, Lon: 24.0297},
	{Name: "Днепр", NameEn: "Dnipro", Country: "Украина", Lat: 48.4647, Lon: 35.0462},
	{Name: "Минск", NameEn: "Minsk", Country: "Беларусь", Lat: 53.9006, Lon: 27.5590},
	{Name: "Алматы", NameEn: "Almaty", Country: "Казахстан", Lat: 43.2220, Lon: 76.8512},
	{Name: "Астана", NameEn: "Astana", Country: "Казахстан", Lat: 51.1694, Lon: 71.4491},
	{Name: "Ташкент", NameEn: "Tashkent", Country: "Узбекистан", Lat: 41.2995, Lon: 69.2401},
	{Name: "Тбилиси", NameEn: "Tbilisi", Country: "Грузия", Lat: 41.7151, Lon: 44.8271},
	{Name: "Ереван", NameEn: "Yerevan", Country: "Армения", Lat: 40.1792, Lon: 44.4991},
	{Name: "Баку", NameEn: "Baku", Country: "Азербайджан", Lat: 40.4093, Lon: 49.8671},
	{Name: "Рига", NameEn: "Riga", Country: "Латвия", Lat: 56.9496, Lon: 24.1052},
	{Name: "Вильнюс", NameEn: "Vilnius", Country: "Литва", Lat: 54.6872, Lon: 25.2797},
	{Name: "Таллин", NameEn: "Tallinn", Country: "Эстония", Lat: 59.4370, Lon: 24.7536},
	{Name: "Варшава", NameEn: "Warsaw", Country: "Польша", Lat: 52.2297, Lon: 21.0122},
	{Name: "Прага", NameEn: "Prague", Country: "Чехия", Lat: 50.0755, Lon: 14.4378},
	{Name: "Берлин", NameEn: "Berlin", Country: "Германия", Lat: 52.5200, Lon: 13.4050},
	{Name: "Мюнхен", NameEn: "Munich", Country: "Германия", Lat: 48.1351, Lon: 11.5820},
	{Name: "Вена", NameEn: "Vienna", Country: "Австрия", Lat: 48.2082, Lon: 16.3738},
	{Name: "Париж", NameEn: "Paris", Country: "Франция", Lat: 48.8566, Lon: 2.3522},
	{Name: "Лондон", NameEn: "London", Country: "Великобритания", Lat: 51.5074, Lon: -0.1278},
	{Name: "Мадрид", NameEn: "Madrid", Country: "Испания", Lat: 40.4168, Lon: -3.7038},
	{Name: "Рим", NameEn: "Rome", Country: "Италия", Lat: 41.9028, Lon: 12.4964},
	{Name: "Амстердам", NameEn: "Amsterdam", Country: "Нидерланды", Lat: 52.3676, Lon: 4.9041},
	{Name: "Стамбул", NameEn: "Istanbul", Country: "Турция", Lat: 41.0082, Lon: 28.9784},
	{Name: "Тель-Авив", NameEn: "Tel Aviv", Country: "Израиль", Lat: 32.0853, Lon: 34.7818},
	{Name: "Дубай", NameEn: "Dubai", Country: "ОАЭ", Lat: 25.2048, Lon: 55.2708},
	{Name: "Нью-Йорк", NameEn: "New York", Country: "США", Lat: 40.7128, Lon: -74.0060},
	{Name: "Лос-Анджелес", NameEn: "Los Angeles", Country: "США", Lat: 34.0522, Lon: -118.2437},
	{Name: "Чикаго", NameEn: "Chicago", Country: "США", Lat: 41.8781, Lon: -87.6298},
	{Name: "Торонто", NameEn: "Toronto", Country: "Канада", Lat: 43.6532, Lon: -79.3832},
	{Name: "Токио", NameEn: "Tokyo", Country: "Япония", Lat: 35.6762, Lon: 139.6503},
	{Name: "Сеул", NameEn: "Seoul", Country: "Южная Корея", Lat: 37.5665, Lon: 126.9780},
	{Name: "Пекин", NameEn: "Beijing", Country: "Китай", Lat: 39.9042, Lon: 116.4074},
	{Name: "Бангкок", NameEn: "Bangkok", Country: "Таиланд", Lat: 13.7563, Lon: 100.5018},
	{Name: "Сингапур", NameEn: "Singapore", Country: "Сингапур", Lat: 1.3521, Lon: 103.8198},
	{Name: "Сидней", NameEn: "Sydney", Country: "Австралия", Lat: -33.8688, Lon: 151.2093},
}

// Search returns cities matching query by Russian/English name or country.
// Prefix matches are ranked ahead of substring matches.
func Search(query string, limit int) []City {
	if limit <= 0 {
		limit = 10
	}
	q := strings.ToLower(strings.TrimSpace(query))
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
		nameRu := strings.ToLower(c.Name)
		nameEn := strings.ToLower(c.NameEn)
		country := strings.ToLower(c.Country)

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
