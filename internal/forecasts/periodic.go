package forecasts

import (
	"fmt"
	"math"
	"sort"
	"time"

	"astro-service/internal/astro"
	"astro-service/internal/domain"
)

// PeriodicRequest defines input parameters for periodic personal forecasts.
type PeriodicRequest struct {
	BirthDate  time.Time `json:"birth_date"`
	TargetDate time.Time `json:"target_date"`
	Latitude   float64   `json:"latitude"`
	Longitude  float64   `json:"longitude"`
	HasTime    bool      `json:"has_time"`
}

// TransitAspect describes a transit-to-natal planetary aspect.
type TransitAspect struct {
	TransitBody   string  `json:"transit_body"`
	TransitSymbol string  `json:"transit_symbol"`
	NatalBody     string  `json:"natal_body"`
	NatalSymbol   string  `json:"natal_symbol"`
	AspectName    string  `json:"aspect_name"`
	AspectSymbol  string  `json:"aspect_symbol"`
	Angle         float64 `json:"angle"`
	Orb           float64 `json:"orb"`
	Harmonious    bool    `json:"harmonious"`
	Description   string  `json:"description"`
}

// DailyForecast holds personal transit forecast for a single day.
type DailyForecast struct {
	Date         string          `json:"date"`
	Weekday      string          `json:"weekday"`
	TransitSun   string          `json:"transit_sun"`
	TransitMoon  string          `json:"transit_moon"`
	OverallScore int             `json:"overall_score"`
	LoveScore    int             `json:"love_score"`
	WorkScore    int             `json:"work_score"`
	EnergyScore  int             `json:"energy_score"`
	Mood         string          `json:"mood"`
	Summary      string          `json:"summary"`
	Advice       string          `json:"advice"`
	Aspects      []TransitAspect `json:"aspects"`
}

// WeeklyDaySummary is a compact daily entry inside a 7-day forecast.
type WeeklyDaySummary struct {
	Date         string `json:"date"`
	Weekday      string `json:"weekday"`
	TransitMoon  string `json:"transit_moon"`
	OverallScore int    `json:"overall_score"`
	Mood         string `json:"mood"`
	KeyAspect    string `json:"key_aspect"`
}

// WeeklyForecast holds a 7-day personal transit forecast.
type WeeklyForecast struct {
	StartDate    string             `json:"start_date"`
	EndDate      string             `json:"end_date"`
	AverageScore int                `json:"average_score"`
	BestDay      string             `json:"best_day"`
	CautionDay   string             `json:"caution_day"`
	Summary      string             `json:"summary"`
	Days         []WeeklyDaySummary `json:"days"`
}

// MonthlyWeekBlock summarizes one week of the target month.
type MonthlyWeekBlock struct {
	Label        string `json:"label"`
	DateRange    string `json:"date_range"`
	AverageScore int    `json:"average_score"`
	Focus        string `json:"focus"`
	KeyTransit   string `json:"key_transit"`
}

// MonthlyForecast holds a monthly personal transit forecast.
type MonthlyForecast struct {
	MonthLabel   string             `json:"month_label"`
	AverageScore int                `json:"average_score"`
	PeakDates    []string           `json:"peak_dates"`
	CautionDates []string           `json:"caution_dates"`
	Summary      string             `json:"summary"`
	Weeks        []MonthlyWeekBlock `json:"weeks"`
}

// SolarReturnPlanet describes a planet's placement in the Solar Return chart.
type SolarReturnPlanet struct {
	Name   string  `json:"name"`
	Symbol string  `json:"symbol"`
	Sign   string  `json:"sign"`
	Degree float64 `json:"degree"`
}

// SolarReturnSummary summarizes the annual Solar Return chart.
type SolarReturnSummary struct {
	Year         int                 `json:"year"`
	Age          int                 `json:"age"`
	ExactUTC     string              `json:"exact_utc"`
	NatalSun     string              `json:"natal_sun"`
	SolarMoon    string              `json:"solar_moon"`
	Ascendant    string              `json:"ascendant,omitempty"`
	Theme        string              `json:"theme"`
	Summary      string              `json:"summary"`
	Planets      []SolarReturnPlanet `json:"planets"`
	ChartSummary string              `json:"chart_summary,omitempty"`
}

// BiorhythmCycle represents one of the four biorhythm sine cycles.
type BiorhythmCycle struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	PeriodDays int     `json:"period_days"`
	Value      float64 `json:"value"`
	Percent    float64 `json:"percent"`
	AbsPercent float64 `json:"abs_percent"`
	Phase      string  `json:"phase"`
	IsCritical bool    `json:"is_critical"`
	Advice     string  `json:"advice"`
}

// BiorhythmTrendDay holds one day's values for the biorhythm trend table/chart.
type BiorhythmTrendDay struct {
	Date         string  `json:"date"`
	Physical     float64 `json:"physical"`
	Emotional    float64 `json:"emotional"`
	Intellectual float64 `json:"intellectual"`
	Intuitive    float64 `json:"intuitive"`
}

// BiorhythmReport holds all four biorhythm cycles and a 7-day trend.
type BiorhythmReport struct {
	BirthDate  string              `json:"birth_date"`
	TargetDate string              `json:"target_date"`
	DaysLived  int                 `json:"days_lived"`
	Composite  float64             `json:"composite"`
	Summary    string              `json:"summary"`
	Cycles     []BiorhythmCycle    `json:"cycles"`
	Trend      []BiorhythmTrendDay `json:"trend"`
}

// PeriodicReport combines all Module A periodic personal forecasts.
type PeriodicReport struct {
	BirthDate   string             `json:"birth_date"`
	TargetDate  string             `json:"target_date"`
	Daily       DailyForecast      `json:"daily"`
	Weekly      WeeklyForecast     `json:"weekly"`
	Monthly     MonthlyForecast    `json:"monthly"`
	SolarReturn SolarReturnSummary `json:"solar_return"`
	Biorhythms  BiorhythmReport    `json:"biorhythms"`
}

var weekdaysRu = [7]string{
	"Воскресенье", "Понедельник", "Вторник", "Среда", "Четверг", "Пятница", "Суббота",
}

var monthsRu = [13]string{
	"", "Январь", "Февраль", "Март", "Апрель", "Май", "Июнь",
	"Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь",
}

type aspectDef struct {
	Name       string
	Symbol     string
	Angle      float64
	Orb        float64
	Harmonious bool
}

var majorAspects = []aspectDef{
	{Name: "Соединение", Symbol: "☌", Angle: 0, Orb: 6, Harmonious: true},
	{Name: "Секстиль", Symbol: "⚹", Angle: 60, Orb: 4.5, Harmonious: true},
	{Name: "Квадрат", Symbol: "□", Angle: 90, Orb: 5.5, Harmonious: false},
	{Name: "Трин", Symbol: "△", Angle: 120, Orb: 5.5, Harmonious: true},
	{Name: "Оппозиция", Symbol: "☍", Angle: 180, Orb: 6, Harmonious: false},
}

// ComputePeriodicReport calculates daily, weekly, monthly, Solar Return, and biorhythm forecasts.
// Optional solarChart can be supplied from the "solar_return" algorithm for ascendant/summary enrichment.
func ComputePeriodicReport(req PeriodicRequest, solarChart *domain.ChartResult) (PeriodicReport, error) {
	if req.BirthDate.IsZero() {
		return PeriodicReport{}, fmt.Errorf("укажите дату рождения")
	}
	target := req.TargetDate.UTC()
	if target.IsZero() {
		target = time.Now().UTC()
	}
	birth := req.BirthDate.UTC()

	natalLons := astro.ComputeTropicalLongitudes(astro.JulianDay(birth))

	daily := buildDailyForecast(natalLons, target)
	weekly := buildWeeklyForecast(natalLons, target)
	monthly := buildMonthlyForecast(natalLons, target)
	solar := buildSolarReturnSummary(birth, target, natalLons["sun"], solarChart)
	bio := ComputeBiorhythms(birth, target)

	return PeriodicReport{
		BirthDate:   birth.Format("2006-01-02"),
		TargetDate:  target.Format("2006-01-02"),
		Daily:       daily,
		Weekly:      weekly,
		Monthly:     monthly,
		SolarReturn: solar,
		Biorhythms:  bio,
	}, nil
}

// ComputeBiorhythms calculates 23/28/33/38-day sine biorhythms from birthDate to targetDate.
func ComputeBiorhythms(birthDate, targetDate time.Time) BiorhythmReport {
	bDay := time.Date(birthDate.UTC().Year(), birthDate.UTC().Month(), birthDate.UTC().Day(), 0, 0, 0, 0, time.UTC)
	tDay := time.Date(targetDate.UTC().Year(), targetDate.UTC().Month(), targetDate.UTC().Day(), 0, 0, 0, 0, time.UTC)
	days := tDay.Sub(bDay).Hours() / 24.0
	if days < 0 {
		days = 0
	}

	specs := []struct {
		id     string
		name   string
		period int
		high   string
		low    string
		crit   string
	}{
		{"physical", "Физический", 23, "Высокая выносливость и тонус; хорошее время для спорта и активных дел.", "Пониженный тонус; избегайте перегрузок и берегите силы.", "Критический день по физике: аккуратнее с нагрузками и режимом сна."},
		{"emotional", "Эмоциональный", 28, "Эмоциональный подъём, открытость и гармоничное общение.", "Повышенная чувствительность; полезно уединение и спокойный ритм.", "Критический эмоциональный день: возможны перепады настроения, не рубите с плеча."},
		{"intellectual", "Интеллектуальный", 33, "Ясность ума, высокая концентрация и лёгкость в обучении.", "Снижение фокуса; лучше отложить сложные расчёты и перепроверять детали.", "Критический интеллектуальный день: перепроверяйте документы и решения."},
		{"intuitive", "Интуитивный", 38, "Обострённое чутьё и точные предчувствия в нестандартных ситуациях.", "Интуиция приглушена; опирайтесь на факты и проверенные планы.", "Критический интуитивный день: не принимайте решений исключительно на эмоциях."},
	}

	cycles := make([]BiorhythmCycle, 0, len(specs))
	var sumPct float64
	var criticalNames []string

	for _, sp := range specs {
		val := math.Sin(2.0 * math.Pi * days / float64(sp.period))
		pct := math.Round(val*1000) / 10
		isCrit := math.Abs(val) < 0.12

		phase := "Подъём"
		advice := sp.high
		switch {
		case isCrit:
			phase = "Критический день"
			advice = sp.crit
			criticalNames = append(criticalNames, sp.name)
		case val >= 0.75:
			phase = "Пик"
		case val <= -0.75:
			phase = "Минимум"
			advice = sp.low
		case val < 0:
			phase = "Спад"
			advice = sp.low
		}

		sumPct += pct
		cycles = append(cycles, BiorhythmCycle{
			ID:         sp.id,
			Name:       sp.name,
			PeriodDays: sp.period,
			Value:      math.Round(val*1000) / 1000,
			Percent:    pct,
			AbsPercent: math.Abs(pct),
			Phase:      phase,
			IsCritical: isCrit,
			Advice:     advice,
		})
	}

	composite := math.Round((sumPct/float64(len(specs)))*10) / 10
	summary := fmt.Sprintf("Прожито дней: %d. Общий индекс биоритмов: %+.1f%%.", int(days), composite)
	if len(criticalNames) > 0 {
		summary += " Внимание — критический переход: " + joinStrings(criticalNames, ", ") + "."
	} else if composite >= 35 {
		summary += " Благоприятный фон для инициатив и активности."
	} else if composite <= -35 {
		summary += " Период восстановления: действуйте в щадящем темпе."
	} else {
		summary += " Сбалансированный день для планомерной работы."
	}

	trend := make([]BiorhythmTrendDay, 0, 7)
	for offset := 0; offset < 7; offset++ {
		d := tDay.AddDate(0, 0, offset)
		dd := days + float64(offset)
		trend = append(trend, BiorhythmTrendDay{
			Date:         d.Format("2006-01-02"),
			Physical:     math.Round(math.Sin(2.0*math.Pi*dd/23.0)*1000) / 10,
			Emotional:    math.Round(math.Sin(2.0*math.Pi*dd/28.0)*1000) / 10,
			Intellectual: math.Round(math.Sin(2.0*math.Pi*dd/33.0)*1000) / 10,
			Intuitive:    math.Round(math.Sin(2.0*math.Pi*dd/38.0)*1000) / 10,
		})
	}

	return BiorhythmReport{
		BirthDate:  bDay.Format("2006-01-02"),
		TargetDate: tDay.Format("2006-01-02"),
		DaysLived:  int(days),
		Composite:  composite,
		Summary:    summary,
		Cycles:     cycles,
		Trend:      trend,
	}
}

func buildDailyForecast(natalLons map[string]float64, target time.Time) DailyForecast {
	noon := time.Date(target.Year(), target.Month(), target.Day(), 12, 0, 0, 0, time.UTC)
	transitLons := astro.ComputeTropicalLongitudes(astro.JulianDay(noon))

	aspects := computeTransitAspects(transitLons, natalLons)
	overall, love, work, energy := scoreAspects(aspects)

	mood := "Сбалансированный день"
	advice := "Поддерживайте привычный ритм, опирайтесь на проверенные задачи и берегите фокус."
	switch {
	case overall >= 72:
		mood = "Благоприятный поток"
		advice = "Хороший момент для важных переговоров, личных инициатив и смелых шагов."
	case overall >= 58:
		mood = "Конструктивный день"
		advice = "Дела идут ровно: сочетайте активность с вниманием к деталям."
	case overall < 45:
		mood = "Напряжённый фон"
		advice = "Не торопите события, избегайте конфликтов и перепроверяйте договорённости."
	}

	sunLabel := formatLonSign(transitLons["sun"])
	moonLabel := formatLonSign(transitLons["moon"])

	summary := fmt.Sprintf("Транзитное Солнце в %s, Луна в %s. ", sunLabel, moonLabel)
	if len(aspects) > 0 {
		top := aspects[0]
		summary += fmt.Sprintf("Ключевой аспект дня: %s %s натал %s (орбис %.1f°).",
			top.TransitBody, top.AspectSymbol, top.NatalBody, top.Orb)
	} else {
		summary += "Ярко выраженных точных транзитных аспектов нет — день проходит спокойно."
	}

	if len(aspects) > 6 {
		aspects = aspects[:6]
	}

	return DailyForecast{
		Date:         noon.Format("2006-01-02"),
		Weekday:      weekdaysRu[int(noon.Weekday())],
		TransitSun:   sunLabel,
		TransitMoon:  moonLabel,
		OverallScore: overall,
		LoveScore:    love,
		WorkScore:    work,
		EnergyScore:  energy,
		Mood:         mood,
		Summary:      summary,
		Advice:       advice,
		Aspects:      aspects,
	}
}

func buildWeeklyForecast(natalLons map[string]float64, target time.Time) WeeklyForecast {
	start := time.Date(target.Year(), target.Month(), target.Day(), 12, 0, 0, 0, time.UTC)
	days := make([]WeeklyDaySummary, 0, 7)

	totalScore := 0
	bestIdx, cautionIdx := 0, 0
	for i := 0; i < 7; i++ {
		d := start.AddDate(0, 0, i)
		df := buildDailyForecast(natalLons, d)
		keyAspect := "Спокойный фон"
		if len(df.Aspects) > 0 {
			a := df.Aspects[0]
			keyAspect = fmt.Sprintf("%s %s %s", a.TransitSymbol, a.AspectSymbol, a.NatalSymbol)
		}
		days = append(days, WeeklyDaySummary{
			Date:         df.Date,
			Weekday:      df.Weekday,
			TransitMoon:  df.TransitMoon,
			OverallScore: df.OverallScore,
			Mood:         df.Mood,
			KeyAspect:    keyAspect,
		})
		totalScore += df.OverallScore
		if df.OverallScore > days[bestIdx].OverallScore {
			bestIdx = i
		}
		if df.OverallScore < days[cautionIdx].OverallScore {
			cautionIdx = i
		}
	}

	avg := totalScore / 7
	bestDay := fmt.Sprintf("%s (%s, %d%%)", days[bestIdx].Date, days[bestIdx].Weekday, days[bestIdx].OverallScore)
	cautionDay := fmt.Sprintf("%s (%s, %d%%)", days[cautionIdx].Date, days[cautionIdx].Weekday, days[cautionIdx].OverallScore)
	summary := fmt.Sprintf("Средний индекс недели — %d%%. Наиболее ресурсный день: %s; более внимательного подхода требует %s.",
		avg, bestDay, cautionDay)

	return WeeklyForecast{
		StartDate:    days[0].Date,
		EndDate:      days[6].Date,
		AverageScore: avg,
		BestDay:      bestDay,
		CautionDay:   cautionDay,
		Summary:      summary,
		Days:         days,
	}
}

func buildMonthlyForecast(natalLons map[string]float64, target time.Time) MonthlyForecast {
	year, month := target.Year(), target.Month()
	firstDay := time.Date(year, month, 1, 12, 0, 0, 0, time.UTC)
	nextMonth := firstDay.AddDate(0, 1, 0)
	daysInMonth := int(nextMonth.Sub(firstDay).Hours() / 24.0)

	var allDays []DailyForecast
	var sumScore int
	for d := 0; d < daysInMonth; d++ {
		df := buildDailyForecast(natalLons, firstDay.AddDate(0, 0, d))
		allDays = append(allDays, df)
		sumScore += df.OverallScore
	}

	avg := 50
	if len(allDays) > 0 {
		avg = sumScore / len(allDays)
	}

	// Pick top 3 peak dates and top 3 caution dates.
	sorted := make([]DailyForecast, len(allDays))
	copy(sorted, allDays)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].OverallScore != sorted[j].OverallScore {
			return sorted[i].OverallScore > sorted[j].OverallScore
		}
		return sorted[i].Date < sorted[j].Date
	})
	var peaks, cautions []string
	for i := 0; i < 3 && i < len(sorted); i++ {
		peaks = append(peaks, fmt.Sprintf("%s (%d%%)", sorted[i].Date, sorted[i].OverallScore))
	}
	for i := len(sorted) - 1; i >= 0 && len(cautions) < 3; i-- {
		cautions = append(cautions, fmt.Sprintf("%s (%d%%)", sorted[i].Date, sorted[i].OverallScore))
	}

	// Group into weekly blocks (1-7, 8-14, 15-21, 22-end).
	ranges := [][2]int{{0, 7}, {7, 14}, {14, 21}, {21, len(allDays)}}
	weeks := make([]MonthlyWeekBlock, 0, 4)
	for idx, r := range ranges {
		if r[0] >= len(allDays) {
			break
		}
		end := r[1]
		if end > len(allDays) {
			end = len(allDays)
		}
		sub := allDays[r[0]:end]
		wSum := 0
		bestAspect := "Спокойная динамика"
		bestOrb := 99.0
		for _, day := range sub {
			wSum += day.OverallScore
			if len(day.Aspects) > 0 && day.Aspects[0].Orb < bestOrb {
				bestOrb = day.Aspects[0].Orb
				a := day.Aspects[0]
				bestAspect = fmt.Sprintf("%s %s %s (%s)", a.TransitBody, a.AspectSymbol, a.NatalBody, day.Date)
			}
		}
		wAvg := wSum / len(sub)
		focus := "Планомерный рост и укрепление позиций"
		if wAvg >= 68 {
			focus = "Высокая продуктивность, удачные возможности"
		} else if wAvg < 48 {
			focus = "Осторожность в решениях, бережный режим"
		}
		weeks = append(weeks, MonthlyWeekBlock{
			Label:        fmt.Sprintf("Неделя %d", idx+1),
			DateRange:    fmt.Sprintf("%s — %s", sub[0].Date, sub[len(sub)-1].Date),
			AverageScore: wAvg,
			Focus:        focus,
			KeyTransit:   bestAspect,
		})
	}

	monthLabel := fmt.Sprintf("%s %d", monthsRu[int(month)], year)
	summary := fmt.Sprintf("%s: общий транзитный индекс %d%%. Сильные дни для начинаний и решений приходятся на пиковые даты, а в напряжённые дни лучше избегать спешки.", monthLabel, avg)

	return MonthlyForecast{
		MonthLabel:   monthLabel,
		AverageScore: avg,
		PeakDates:    peaks,
		CautionDates: cautions,
		Summary:      summary,
		Weeks:        weeks,
	}
}

func buildSolarReturnSummary(birth, target time.Time, natalSunLon float64, solarChart *domain.ChartResult) SolarReturnSummary {
	year := target.Year()
	approx := time.Date(year, birth.Month(), birth.Day(), birth.Hour(), birth.Minute(), 0, 0, time.UTC)
	srTime := astro.FindSolarReturn(natalSunLon, approx)
	srLons := astro.ComputeTropicalLongitudes(astro.JulianDay(srTime))

	age := year - birth.Year()
	if age < 0 {
		age = 0
	}

	planets := make([]SolarReturnPlanet, 0, 7)
	for _, b := range astro.Bodies[:7] {
		lon := srLons[b.ID]
		idx := int(astro.NormalizeDeg(lon)/30.0) % 12
		deg := math.Mod(astro.NormalizeDeg(lon), 30.0)
		planets = append(planets, SolarReturnPlanet{
			Name:   b.Name,
			Symbol: b.Symbol,
			Sign:   astro.Signs[idx].Symbol + " " + astro.Signs[idx].Name,
			Degree: math.Round(deg*100) / 100,
		})
	}

	natalSunLabel := formatLonSign(natalSunLon)
	solarMoonLabel := formatLonSign(srLons["moon"])
	moonSignIdx := int(astro.NormalizeDeg(srLons["moon"])/30.0) % 12
	moonEl := astro.Signs[moonSignIdx].Element

	theme := "Год личного обновления и укрепления ключевых целей"
	switch moonEl {
	case domain.ElementFire:
		theme = "Год активной инициативы, смелых проектов и яркой самореализации"
	case domain.ElementEarth:
		theme = "Год практических результатов, финансов и материальной устойчивости"
	case domain.ElementAir:
		theme = "Год обучения, новых связей, переговоров и интеллектуальных идей"
	case domain.ElementWater:
		theme = "Год внутренней глубины, семьи, интуиции и эмоционального обновления"
	}

	var ascLabel, chartSummary string
	if solarChart != nil {
		chartSummary = solarChart.Summary
		if len(solarChart.HouseCusps) > 0 {
			ascLabel = formatLonSign(solarChart.HouseCusps[0])
		}
	}

	summary := fmt.Sprintf("Соляр %d года (%d лет): точное возвращение Солнца в %s происходит %s. Луна соляра в %s задаёт главный эмоциональный фон года.",
		year, age, natalSunLabel, srTime.Format("2006-01-02 15:04 UTC"), solarMoonLabel)

	return SolarReturnSummary{
		Year:         year,
		Age:          age,
		ExactUTC:     srTime.Format("2006-01-02 15:04 UTC"),
		NatalSun:     natalSunLabel,
		SolarMoon:    solarMoonLabel,
		Ascendant:    ascLabel,
		Theme:        theme,
		Summary:      summary,
		Planets:      planets,
		ChartSummary: chartSummary,
	}
}

func computeTransitAspects(transitLons, natalLons map[string]float64) []TransitAspect {
	transitBodies := astro.Bodies[:7] // Sun..Saturn
	natalBodies := astro.Bodies[:7]

	var out []TransitAspect
	for _, tb := range transitBodies {
		tLon := transitLons[tb.ID]
		for _, nb := range natalBodies {
			nLon := natalLons[nb.ID]
			diff := math.Abs(astro.NormalizeDeg(tLon) - astro.NormalizeDeg(nLon))
			if diff > 180 {
				diff = 360 - diff
			}
			for _, asp := range majorAspects {
				orb := math.Abs(diff - asp.Angle)
				if orb <= asp.Orb {
					harm := asp.Harmonious
					if asp.Angle == 0 && (tb.ID == "saturn" || tb.ID == "mars") && (nb.ID == "moon" || nb.ID == "venus") {
						harm = false
					}
					tone := "гармоничный"
					if !harm {
						tone = "напряжённый"
					}
					desc := fmt.Sprintf("Транзитный %s в аспекте %s (%s) к натальному %s", tb.Name, asp.Name, tone, nb.Name)
					out = append(out, TransitAspect{
						TransitBody:   tb.Name,
						TransitSymbol: tb.Symbol,
						NatalBody:     nb.Name,
						NatalSymbol:   nb.Symbol,
						AspectName:    asp.Name,
						AspectSymbol:  asp.Symbol,
						Angle:         asp.Angle,
						Orb:           math.Round(orb*100) / 100,
						Harmonious:    harm,
						Description:   desc,
					})
					break
				}
			}
		}
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].Orb < out[j].Orb
	})
	return out
}

func scoreAspects(aspects []TransitAspect) (overall, love, work, energy int) {
	overall, love, work, energy = 58, 58, 58, 58
	for _, a := range aspects {
		weight := 1.0 - (a.Orb / 7.0)
		if weight < 0.2 {
			weight = 0.2
		}
		delta := int(math.Round(7.0 * weight))
		if !a.Harmonious {
			delta = -delta
		}
		overall += delta
		switch a.NatalBody {
		case "Венера", "Луна":
			love += delta * 2
		case "Меркурий", "Сатурн", "Юпитер":
			work += delta * 2
		case "Марс", "Солнце":
			energy += delta * 2
		}
		switch a.TransitBody {
		case "Венера", "Луна":
			love += delta
		case "Меркурий", "Сатурн":
			work += delta
		case "Марс", "Солнце":
			energy += delta
		}
	}
	return clampScore(overall), clampScore(love), clampScore(work), clampScore(energy)
}

func clampScore(v int) int {
	if v < 15 {
		return 15
	}
	if v > 98 {
		return 98
	}
	return v
}

func formatLonSign(lon float64) string {
	norm := astro.NormalizeDeg(lon)
	idx := int(norm/30.0) % 12
	deg := math.Mod(norm, 30.0)
	return fmt.Sprintf("%s %s %.1f°", astro.Signs[idx].Symbol, astro.Signs[idx].Name, deg)
}

func joinStrings(items []string, sep string) string {
	if len(items) == 0 {
		return ""
	}
	res := items[0]
	for i := 1; i < len(items); i++ {
		res += sep + items[i]
	}
	return res
}
