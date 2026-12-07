package calendar

import (
	"fmt"
	"math"
	"sort"
	"time"

	"astro-service/internal/astro"
)

// RetroWindow represents one continuous retrograde period of a planet within a year.
type RetroWindow struct {
	Body      string `json:"body"`
	Symbol    string `json:"symbol"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	StartSign string `json:"start_sign"`
	EndSign   string `json:"end_sign"`
	Days      int    `json:"days"`
}

// RetrogradeYearReport holds currently retrograde planets and all annual retrograde windows.
type RetrogradeYearReport struct {
	Year           int           `json:"year"`
	ActiveNow      []string      `json:"active_now"`
	StationaryNow  []string      `json:"stationary_now"`
	Windows        []RetroWindow `json:"windows"`
}

// BuildRetrogradeYear scans every day of year to detect all planetary retrograde windows.
func BuildRetrogradeYear(year int, now time.Time) RetrogradeYearReport {
	if year < 1900 || year > 2100 {
		year = now.UTC().Year()
	}
	bodies := []astro.BodySpec{
		{ID: "mercury", Name: "Меркурий", Symbol: "☿"},
		{ID: "venus", Name: "Венера", Symbol: "♀"},
		{ID: "mars", Name: "Марс", Symbol: "♂"},
		{ID: "jupiter", Name: "Юпитер", Symbol: "♃"},
		{ID: "saturn", Name: "Сатурн", Symbol: "♄"},
		{ID: "uranus", Name: "Уран", Symbol: "♅"},
		{ID: "neptune", Name: "Нептун", Symbol: "♆"},
		{ID: "pluto", Name: "Плутон", Symbol: "♇"},
	}

	isRetroAt := func(t time.Time, id string) (bool, bool, string) {
		jd := astro.JulianDay(t)
		cur := astro.ComputeTropicalLongitudes(jd)[id]
		before := astro.ComputeTropicalLongitudes(jd - 0.25)[id]
		after := astro.ComputeTropicalLongitudes(jd + 0.25)[id]
		diff := after - before
		for diff > 180 {
			diff -= 360
		}
		for diff < -180 {
			diff += 360
		}
		speed := diff / 0.5
		sign := astro.Signs[int(cur/30.0)%12]
		stat := math.Abs(speed) < 0.05
		return diff < 0, stat, sign.Symbol + " " + sign.Name
	}

	var activeNow, stationaryNow []string
	for _, b := range bodies {
		r, st, sign := isRetroAt(now.UTC(), b.ID)
		if r {
			activeNow = append(activeNow, fmt.Sprintf("%s %s (%s)", b.Symbol, b.Name, sign))
		}
		if st {
			stationaryNow = append(stationaryNow, fmt.Sprintf("%s %s (%s)", b.Symbol, b.Name, sign))
		}
	}

	startYear := time.Date(year, 1, 1, 12, 0, 0, 0, time.UTC)
	endYear := time.Date(year, 12, 31, 12, 0, 0, 0, time.UTC)

	var windows []RetroWindow
	for _, b := range bodies {
		inRetro := false
		var wStart time.Time
		var wStartSign string
		var lastSign string
		for dt := startYear; !dt.After(endYear); dt = dt.AddDate(0, 0, 1) {
			r, _, sign := isRetroAt(dt, b.ID)
			if r && !inRetro {
				inRetro = true
				wStart = dt
				wStartSign = sign
			} else if !r && inRetro {
				inRetro = false
				days := int(dt.Sub(wStart).Hours()/24.0) + 1
				windows = append(windows, RetroWindow{
					Body:      b.Name,
					Symbol:    b.Symbol,
					StartDate: wStart.Format("2006-01-02"),
					EndDate:   dt.AddDate(0, 0, -1).Format("2006-01-02"),
					StartSign: wStartSign,
					EndSign:   lastSign,
					Days:      days,
				})
			}
			lastSign = sign
		}
		if inRetro {
			days := int(endYear.Sub(wStart).Hours()/24.0) + 1
			windows = append(windows, RetroWindow{
				Body:      b.Name,
				Symbol:    b.Symbol,
				StartDate: wStart.Format("2006-01-02"),
				EndDate:   endYear.Format("2006-01-02"),
				StartSign: wStartSign,
				EndSign:   lastSign,
				Days:      days,
			})
		}
	}

	sort.Slice(windows, func(i, j int) bool {
		return windows[i].StartDate < windows[j].StartDate
	})

	return RetrogradeYearReport{
		Year:          year,
		ActiveNow:     activeNow,
		StationaryNow: stationaryNow,
		Windows:       windows,
	}
}

// ZodiacForecast describes a transit-driven daily/weekly forecast for one Zodiac sign.
type ZodiacForecast struct {
	SignName    string `json:"sign_name"`
	SignSymbol  string `json:"sign_symbol"`
	Element     string `json:"element"`
	LoveScore   int    `json:"love_score"`
	WorkScore   int    `json:"work_score"`
	EnergyScore int    `json:"energy_score"`
	KeyTransit  string `json:"key_transit"`
	DailyText   string `json:"daily_text"`
	WeeklyText  string `json:"weekly_text"`
}

// BuildZodiacHoroscope computes transit-based forecasts for all 12 Zodiac signs.
func BuildZodiacHoroscope(now time.Time) []ZodiacForecast {
	jd := astro.JulianDay(now.UTC())
	lons := astro.ComputeTropicalLongitudes(jd)
	sunSignIdx := int(lons["sun"]/30.0) % 12
	moonSignIdx := int(lons["moon"]/30.0) % 12
	venusSignIdx := int(lons["venus"]/30.0) % 12
	marsSignIdx := int(lons["mars"]/30.0) % 12
	jupSignIdx := int(lons["jupiter"]/30.0) % 12

	aspectScore := func(a, b int) int {
		d := (a - b + 12) % 12
		switch d {
		case 0:
			return 18 // conjunction
		case 4, 8:
			return 15 // trine
		case 2, 10:
			return 10 // sextile
		case 3, 9:
			return -8 // square
		case 6:
			return -6 // opposition
		default:
			return 2
		}
	}

	out := make([]ZodiacForecast, 0, 12)
	for i, s := range astro.Signs {
		love := clampScore(68 + aspectScore(i, venusSignIdx) + aspectScore(i, moonSignIdx)/2)
		work := clampScore(68 + aspectScore(i, sunSignIdx) + aspectScore(i, jupSignIdx))
		energy := clampScore(68 + aspectScore(i, marsSignIdx) + aspectScore(i, sunSignIdx)/2)

		var highlights []string
		if (i-jupSignIdx+12)%12 == 0 || (i-jupSignIdx+12)%12 == 4 || (i-jupSignIdx+12)%12 == 8 {
			highlights = append(highlights, "Гармоничный Юпитер расширяет возможности")
		}
		if (i-venusSignIdx+12)%12 == 0 || (i-venusSignIdx+12)%12 == 4 || (i-venusSignIdx+12)%12 == 8 {
			highlights = append(highlights, "Поддержка Венеры в отношениях и финансах")
		}
		if (i-marsSignIdx+12)%12 == 3 || (i-marsSignIdx+12)%12 == 9 || (i-marsSignIdx+12)%12 == 6 {
			highlights = append(highlights, "Динамичный Марс требует выдержки и фокуса")
		}
		if len(highlights) == 0 {
			highlights = append(highlights, fmt.Sprintf("Луна в знаке %s задаёт ровный рабочий ритм", astro.Signs[moonSignIdx].Name))
		}

		daily := fmt.Sprintf("Сегодня Солнце в знаке %s, а Луна в знаке %s. %s.",
			astro.Signs[sunSignIdx].Name, astro.Signs[moonSignIdx].Name, highlights[0])
		weekly := fmt.Sprintf("На неделе фокус на балансе стихии %s: в любви %d%%, в делах %d%%, запас энергии %d%%. Используйте сильные дни для переговоров и личных инициатив.",
			s.Element, love, work, energy)

		out = append(out, ZodiacForecast{
			SignName:    s.Name,
			SignSymbol:  s.Symbol,
			Element:     string(s.Element),
			LoveScore:   love,
			WorkScore:   work,
			EnergyScore: energy,
			KeyTransit:  highlights[0],
			DailyText:   daily,
			WeeklyText:  weekly,
		})
	}
	return out
}

func clampScore(v int) int {
	if v < 35 {
		return 35
	}
	if v > 98 {
		return 98
	}
	return v
}

// GlossaryTerm describes one astrological/esoteric term in the catalog.
type GlossaryTerm struct {
	Term     string
	Category string
	Summary  string
}

// BornTodayPerson describes a notable figure with birth data for instant chart building.
type BornTodayPerson struct {
	Name      string
	Role      string
	BirthDate string // YYYY-MM-DD
	City      string
	Lat       float64
	Lon       float64
	ExactDay  bool
}

// GlossaryTerms lists key terms across Western, Vedic, Human Design, BaZi, and Destiny Matrix.
var GlossaryTerms = []GlossaryTerm{
	{Term: "Айанамша (Лахири / Рамана)", Category: "Джйотиш", Summary: "Угловая разница между тропическим и сидерическим (звёздным) зодиаком (~24° в XXI веке)."},
	{Term: "Асцендент (ASC)", Category: "Дома", Summary: "Восходящий градус эклиптики на восточном горизонте в момент рождения; вершина 1-го дома."},
	{Term: "Афетика", Category: "Достоинства", Summary: "Оценка силы планеты в знаке: Обитель (+5), Экзальтация (+4), Перегрин (0), Падение (-4), Изгнание (-5)."},
	{Term: "Аштакута", Category: "Джйотиш", Summary: "Ведическая система оценки совместимости по Луне из 8 факторов (максимум 36 баллов)."},
	{Term: "Взаимная рецепция", Category: "Достоинства", Summary: "Положение, при котором две планеты находятся в знаках управления друг друга и взаимно усиливаются."},
	{Term: "Вимшоттари Даша", Category: "Джйотиш", Summary: "120-летний лунный цикл планетных периодов (Махадаша и Антардаша)."},
	{Term: "Выход за пределы (OOB)", Category: "Склонение", Summary: "Состояние планеты, чьё склонение превышает максимум Солнца (±23.44°), дающее нестандартное проявление."},
	{Term: "Годовые профекции", Category: "Традиция", Summary: "Эллинистическая техника: каждый год жизни активирует следующий дом (возраст mod 12 + 1) и его управителя."},
	{Term: "Господин Дня", Category: "Ба Цзы", Summary: "Небесный ствол дня рождения в китайской карте 4 Столпов — ядро личности."},
	{Term: "Дизайн Человека (-88°)", Category: "Дизайн Человека", Summary: "Расчёт 64 ворот И-Цзин на момент рождения (Личность) и за 88° дуги Солнца до рождения (Дизайн)."},
	{Term: "Жребий (Колесо) Фортуны", Category: "Традиция", Summary: "Арабская точка материальной гармонии и удачи: ASC + Луна − Солнце (день) или ASC + Солнце − Луна (ночь)."},
	{Term: "Кармический хвост", Category: "Матрица судьбы", Summary: "Нижний триплет Матрицы судьбы (3 Аркана), отражающий главные задачи души из прошлого."},
	{Term: "Лилит и Селена", Category: "Авестийская школа", Summary: "Фиктивные точки лунной орбиты: Чёрная Луна (точка искушений) и Белая Луна (нравственный ориентир)."},
	{Term: "Накшатра", Category: "Джйотиш", Summary: "Одна из 27 лунных стоянок по 13°20' сидерического зодиака, делящаяся на 4 пады."},
	{Term: "Ретроградность (℞)", Category: "Движение", Summary: "Кажущееся попятное движение планеты с Земли, направляющее её энергию внутрь и на пересмотр."},
	{Term: "Секта карты", Category: "Традиция", Summary: "Деление карты на Дневную (Солнце над горизонтом) и Ночную (Солнце под горизонтом)."},
	{Term: "Синастрия и Композит", Category: "Совместимость", Summary: "Наложение двух карт друг на друга (Синастрия) или расчёт средних точек (Композит)."},
	{Term: "Стационарность (S)", Category: "Движение", Summary: "Момент остановки планеты перед разворотом к ретроградному или директному движению."},
}

var notablePeople = []BornTodayPerson{
	{Name: "Альберт Эйнштейн", Role: "Физик", BirthDate: "1879-03-14", City: "Берлин", Lat: 48.4011, Lon: 9.9876},
	{Name: "Никола Тесла", Role: "Изобретатель", BirthDate: "1856-07-10", City: "Белград", Lat: 44.5600, Lon: 15.3700},
	{Name: "Леонардо да Винчи", Role: "Художник и учёный", BirthDate: "1452-04-15", City: "Рим", Lat: 43.7833, Lon: 10.9167},
	{Name: "Илон Маск", Role: "Предприниматель", BirthDate: "1971-06-28", City: "Лондон", Lat: -25.7479, Lon: 28.2293},
	{Name: "Стив Джобс", Role: "Инженер и визионер", BirthDate: "1955-02-24", City: "Лос-Анджелес", Lat: 37.7749, Lon: -122.4194},
	{Name: "Карл Густав Юнг", Role: "Психолог", BirthDate: "1875-07-26", City: "Вена", Lat: 47.5964, Lon: 9.3225},
	{Name: "Мария Кюри", Role: "Физик и химик", BirthDate: "1867-11-07", City: "Варшава", Lat: 52.2297, Lon: 21.0122},
	{Name: "Вольфганг Моцарт", Role: "Композитор", BirthDate: "1756-01-27", City: "Вена", Lat: 47.8095, Lon: 13.0550},
	{Name: "Ада Лавлейс", Role: "Первый программист", BirthDate: "1815-12-10", City: "Лондон", Lat: 51.5074, Lon: -0.1278},
	{Name: "Фёдор Достоевский", Role: "Писатель", BirthDate: "1821-11-11", City: "Москва", Lat: 55.7558, Lon: 37.6173},
	{Name: "Юрий Гагарин", Role: "Космонавт", BirthDate: "1934-03-09", City: "Москва", Lat: 55.5500, Lon: 35.0000},
	{Name: "Наполеон Бонапарт", Role: "Полководец", BirthDate: "1769-08-15", City: "Париж", Lat: 41.9192, Lon: 8.7386},
}

// NotableForDate returns notable people matching month/day (or same month, fallback to all).
func NotableForDate(now time.Time) []BornTodayPerson {
	m := now.Month()
	d := now.Day()
	var out []BornTodayPerson
	for _, p := range notablePeople {
		t, err := time.Parse("2006-01-02", p.BirthDate)
		if err != nil {
			continue
		}
		if t.Month() == m && t.Day() == d {
			p.ExactDay = true
			out = append(out, p)
		} else if t.Month() == m {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		out = append(out, notablePeople...)
	}
	return out
}
