package calendar

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"astro-service/internal/algorithms"
	"astro-service/internal/astro"
)

// CalendarDay holds daily astronomical, lunar, transit, and electional data.
type CalendarDay struct {
	Date         string   `json:"date"`
	Day          int      `json:"day"`
	Weekday      int      `json:"weekday"` // 1=Mon..7=Sun
	MoonPhase    string   `json:"moon_phase"`
	MoonIllum    int      `json:"moon_illum"`
	LunarDay     int      `json:"lunar_day"`
	MoonSign     string   `json:"moon_sign"`
	Nakshatra    string   `json:"nakshatra"`
	RetroPlanets []string `json:"retro_planets,omitempty"`
	Eclipse      string   `json:"eclipse,omitempty"`
	TransitPeaks []string `json:"transit_peaks,omitempty"`
	Score        int      `json:"score"`
	Verdict      string   `json:"verdict"`
}

// ElectionalPick represents one top favorable day for a chosen goal.
type ElectionalPick struct {
	Date    string   `json:"date"`
	Score   int      `json:"score"`
	Reasons []string `json:"reasons"`
}

// MonthCalendar holds all days of a month and Top-5 electional recommendations.
type MonthCalendar struct {
	Year      int              `json:"year"`
	Month     int              `json:"month"`
	MonthName string           `json:"month_name"`
	Goal      string           `json:"goal"`
	GoalName  string           `json:"goal_name"`
	HasBirth  bool             `json:"has_birth"`
	Days      []CalendarDay    `json:"days"`
	TopDates  []ElectionalPick `json:"top_dates"`
}

var monthNamesRu = [13]string{
	"", "Январь", "Февраль", "Март", "Апрель", "Май", "Июнь",
	"Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь",
}

// GoalOptions lists supported electional astrology goals.
var GoalOptions = []struct {
	ID   string
	Name string
}{
	{ID: "general", Name: "Общий фон и важные дела"},
	{ID: "business", Name: "Переговоры, сделки и договоры"},
	{ID: "project", Name: "Запуск нового проекта"},
	{ID: "love", Name: "Свидания, брак и отношения"},
	{ID: "travel", Name: "Поездки и переезд"},
	{ID: "finance", Name: "Финансы и крупные покупки"},
}

func goalLabel(id string) string {
	for _, g := range GoalOptions {
		if g.ID == id {
			return g.Name
		}
	}
	return "Общий фон и важные дела"
}

// BuildMonthCalendar computes lunar phases, eclipses, personal transits, and Top-5 electional picks for a month.
func BuildMonthCalendar(year, month int, birthDate *time.Time, goal string) MonthCalendar {
	if month < 1 || month > 12 {
		month = int(time.Now().Month())
	}
	if year < 1900 || year > 2100 {
		year = time.Now().Year()
	}
	if goal == "" {
		goal = "general"
	}

	var natalLons map[string]float64
	hasBirth := birthDate != nil && !birthDate.IsZero()
	if hasBirth {
		natalLons = astro.ComputeTropicalLongitudes(astro.JulianDay(birthDate.UTC()))
	}

	firstDay := time.Date(year, time.Month(month), 1, 12, 0, 0, 0, time.UTC)
	daysInMonth := firstDay.AddDate(0, 1, -1).Day()

	type scoredDay struct {
		date    string
		score   int
		reasons []string
	}
	var candidates []scoredDay
	days := make([]CalendarDay, 0, daysInMonth)

	transitBodies := []struct {
		id, name, sym string
	}{
		{"sun", "Солнце", "☉"},
		{"venus", "Венера", "♀"},
		{"mars", "Марс", "♂"},
		{"jupiter", "Юпитер", "♃"},
		{"saturn", "Сатурн", "♄"},
	}

	for d := 1; d <= daysInMonth; d++ {
		dt := time.Date(year, time.Month(month), d, 12, 0, 0, 0, time.UTC)
		jd := astro.JulianDay(dt)
		lons := astro.ComputeTropicalLongitudes(jd)
		before := astro.ComputeTropicalLongitudes(jd - 0.25)
		after := astro.ComputeTropicalLongitudes(jd + 0.25)

		sunLon := lons["sun"]
		moonLon := lons["moon"]
		phaseAngle := astro.NormalizeDeg(moonLon - sunLon)
		illum := int(math.Round((1.0 - math.Cos(phaseAngle*math.Pi/180.0)) / 2.0 * 100.0))
		lunarDay := int(math.Floor(phaseAngle/12.0)) + 1
		if lunarDay < 1 {
			lunarDay = 1
		} else if lunarDay > 30 {
			lunarDay = 30
		}

		phaseName := moonPhaseName(phaseAngle)
		moonSignIdx := int(moonLon/30.0) % 12
		moonSign := astro.Signs[moonSignIdx].Symbol + " " + astro.Signs[moonSignIdx].Name
		sidMoon := astro.NormalizeDeg(moonLon - astro.LahiriAyanamsha(jd))
		nak, _, _, _ := algorithms.NakshatraAt(sidMoon)

		var retro []string
		retroMap := map[string]bool{}
		for _, b := range astro.Bodies {
			if b.ID == "sun" || b.ID == "moon" {
				continue
			}
			diff := after[b.ID] - before[b.ID]
			for diff > 180 {
				diff -= 360
			}
			for diff < -180 {
				diff += 360
			}
			if diff < 0 {
				retro = append(retro, b.Symbol+" "+b.Name+" ℞")
				retroMap[b.ID] = true
			}
		}

		// Eclipse proximity check (New or Full Moon within 15 deg of Lunar Nodes)
		eclipse := ""
		node := astro.MeanNorthNode(jd)
		nodeDist := math.Min(angleDist(sunLon, node), angleDist(sunLon, astro.NormalizeDeg(node+180)))
		if nodeDist <= 15.0 {
			if phaseAngle <= 12.0 || phaseAngle >= 348.0 {
				eclipse = "Солнечное затмение / коридор"
			} else if math.Abs(phaseAngle-180.0) <= 12.0 {
				eclipse = "Лунное затмение / коридор"
			}
		}

		score := 62
		var reasons []string
		if phaseAngle > 15 && phaseAngle < 165 {
			score += 8
			reasons = append(reasons, "Растущая Луна")
		}
		if moonSignIdx == 1 || moonSignIdx == 3 || moonSignIdx == 4 || moonSignIdx == 6 || moonSignIdx == 8 {
			score += 6
		}
		if eclipse != "" {
			score -= 22
			reasons = append(reasons, eclipse)
		}

		switch goal {
		case "business":
			if !retroMap["mercury"] {
				score += 12
				reasons = append(reasons, "Директный Меркурий")
			} else {
				score -= 18
			}
			if moonSignIdx == 2 || moonSignIdx == 5 || moonSignIdx == 6 || moonSignIdx == 9 {
				score += 6
			}
		case "project":
			if phaseAngle > 15 && phaseAngle < 135 {
				score += 12
				reasons = append(reasons, "Растущая Луна для старта")
			}
			if !retroMap["mars"] && !retroMap["mercury"] {
				score += 8
			}
		case "love":
			if !retroMap["venus"] {
				score += 12
				reasons = append(reasons, "Директная Венера")
			} else {
				score -= 18
			}
			if moonSignIdx == 1 || moonSignIdx == 6 || moonSignIdx == 11 {
				score += 8
				reasons = append(reasons, "Гармоничный знак Луны")
			}
		case "travel":
			if !retroMap["mercury"] && !retroMap["mars"] {
				score += 10
				reasons = append(reasons, "Чистые Меркурий и Марс")
			} else if retroMap["mercury"] {
				score -= 14
			}
			if moonSignIdx == 2 || moonSignIdx == 8 || moonSignIdx == 10 {
				score += 7
			}
		case "finance":
			if !retroMap["venus"] && !retroMap["jupiter"] {
				score += 12
				reasons = append(reasons, "Сильные Венера и Юпитер")
			} else if retroMap["venus"] {
				score -= 14
			}
			if moonSignIdx == 1 || moonSignIdx == 9 {
				score += 8
			}
		default:
			if !retroMap["mercury"] {
				score += 5
			}
		}

		var peaks []string
		if hasBirth {
			for _, tb := range transitBodies {
				tLon := lons[tb.id]
				for _, nb := range transitBodies {
					nLon := natalLons[nb.id]
					sep := angleDist(tLon, nLon)
					switch {
					case sep <= 1.5:
						peaks = append(peaks, fmt.Sprintf("%s %s ☌ %s", tb.sym, tb.name, nb.name))
						score += 6
						reasons = append(reasons, fmt.Sprintf("Точное соединение %s–%s", tb.name, nb.name))
					case math.Abs(sep-120.0) <= 1.5:
						peaks = append(peaks, fmt.Sprintf("%s %s △ %s", tb.sym, tb.name, nb.name))
						score += 8
						reasons = append(reasons, fmt.Sprintf("Трин %s–%s", tb.name, nb.name))
					case math.Abs(sep-60.0) <= 1.5:
						peaks = append(peaks, fmt.Sprintf("%s %s ⚹ %s", tb.sym, tb.name, nb.name))
						score += 5
					case math.Abs(sep-90.0) <= 1.5:
						peaks = append(peaks, fmt.Sprintf("%s %s □ %s", tb.sym, tb.name, nb.name))
						score -= 6
					case math.Abs(sep-180.0) <= 1.5:
						peaks = append(peaks, fmt.Sprintf("%s %s ☍ %s", tb.sym, tb.name, nb.name))
						score -= 5
					}
				}
			}
			if len(peaks) > 3 {
				peaks = peaks[:3]
			}
		}

		if score > 99 {
			score = 99
		} else if score < 15 {
			score = 15
		}

		verdict := "Ровный день"
		if score >= 80 {
			verdict = "Благоприятный"
		} else if score < 50 {
			verdict = "Напряжённый"
		}

		wd := int(dt.Weekday())
		if wd == 0 {
			wd = 7
		}

		dateISO := dt.Format("2006-01-02")
		days = append(days, CalendarDay{
			Date:         dateISO,
			Day:          d,
			Weekday:      wd,
			MoonPhase:    phaseName,
			MoonIllum:    illum,
			LunarDay:     lunarDay,
			MoonSign:     moonSign,
			Nakshatra:    nak,
			RetroPlanets: retro,
			Eclipse:      eclipse,
			TransitPeaks: peaks,
			Score:        score,
			Verdict:      verdict,
		})

		if len(reasons) == 0 {
			reasons = append(reasons, phaseName, "Луна в "+moonSign)
		}
		candidates = append(candidates, scoredDay{date: dateISO, score: score, reasons: uniqueStrs(reasons)})
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].score == candidates[j].score {
			return candidates[i].date < candidates[j].date
		}
		return candidates[i].score > candidates[j].score
	})
	limit := 5
	if len(candidates) < limit {
		limit = len(candidates)
	}
	top := make([]ElectionalPick, 0, limit)
	for _, c := range candidates[:limit] {
		top = append(top, ElectionalPick{
			Date:    c.date,
			Score:   c.score,
			Reasons: c.reasons,
		})
	}

	return MonthCalendar{
		Year:      year,
		Month:     month,
		MonthName: monthNamesRu[month],
		Goal:      goal,
		GoalName:  goalLabel(goal),
		HasBirth:  hasBirth,
		Days:      days,
		TopDates:  top,
	}
}

func moonPhaseName(phaseAngle float64) string {
	switch {
	case phaseAngle < 22.5 || phaseAngle >= 337.5:
		return "Новолуние"
	case phaseAngle < 67.5:
		return "Растущий серп"
	case phaseAngle < 112.5:
		return "Первая четверть"
	case phaseAngle < 157.5:
		return "Растущая Луна"
	case phaseAngle < 202.5:
		return "Полнолуние"
	case phaseAngle < 247.5:
		return "Убывающая Луна"
	case phaseAngle < 292.5:
		return "Последняя четверть"
	default:
		return "Старая Луна"
	}
}

func angleDist(a, b float64) float64 {
	d := math.Mod(math.Abs(a-b), 360.0)
	if d > 180 {
		return 360.0 - d
	}
	return d
}

func uniqueStrs(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}
