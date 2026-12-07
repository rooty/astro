package render

import (
	"fmt"
	"strings"

	"astro-service/internal/domain"
)

// RenderMarkdown formats a ChartResult as a clean Markdown document suitable for notes or AI analysis.
func RenderMarkdown(res domain.ChartResult) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# Астрологический расчёт (%s)\n\n", res.AlgorithmName))
	b.WriteString(fmt.Sprintf("- **Дата (UTC):** %s\n", res.Input.Date.UTC().Format("2006-01-02 15:04")))
	if res.Input.EventDate != nil && !res.Input.EventDate.IsZero() {
		b.WriteString(fmt.Sprintf("- **Дата события (UTC):** %s\n", res.Input.EventDate.UTC().Format("2006-01-02 15:04")))
	}
	if res.Input.PartnerDate != nil && !res.Input.PartnerDate.IsZero() {
		b.WriteString(fmt.Sprintf("- **Дата партнёра (UTC):** %s\n", res.Input.PartnerDate.UTC().Format("2006-01-02 15:04")))
	}
	b.WriteString(fmt.Sprintf("- **Координаты:** %.4f, %.4f\n", res.Input.Latitude, res.Input.Longitude))
	b.WriteString(fmt.Sprintf("- **Сводка:** %s\n\n", res.Summary))

	if res.Traditional != nil {
		tr := res.Traditional
		b.WriteString("## Традиция, Луна и Профекция\n\n")
		b.WriteString(fmt.Sprintf("- **Секта:** %s\n", tr.Sect))
		b.WriteString(fmt.Sprintf("- **Фаза Луны:** %s (освещённость %.1f%%, %d-й лунный день)\n", tr.MoonPhase, tr.MoonIllumPct, tr.LunarDay))
		if tr.FortuneHouse > 0 {
			b.WriteString(fmt.Sprintf("- **Колесо Фортуны:** %.2f° %s (%d-й дом)\n", tr.FortuneDegree, tr.FortuneSign, tr.FortuneHouse))
		} else {
			b.WriteString(fmt.Sprintf("- **Колесо Фортуны:** %.2f° %s\n", tr.FortuneDegree, tr.FortuneSign))
		}
		b.WriteString(fmt.Sprintf("- **Годовая профекция (возраст %d):** %d-й дом (%s), владыка года — **%s**\n\n", tr.ProfectionAge, tr.ProfectionHouse, tr.ProfectionSign, tr.ProfectionLord))
	}

	b.WriteString("## Положения небесных тел\n\n")
	b.WriteString("| Тело | Знак | Градус | Дек. | Склонение | Дом | Афетика | Накшатра | Движение |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|---|\n")
	for _, p := range res.Positions {
		house := "—"
		if p.House > 0 {
			house = fmt.Sprintf("%d", p.House)
		}
		var flags []string
		if p.Retrograde {
			flags = append(flags, "℞")
		}
		if p.Stationary {
			flags = append(flags, "Стац.")
		}
		if p.OutOfBounds {
			flags = append(flags, "OOB")
		}
		moveStr := strings.Join(flags, " ")
		nak := "—"
		if p.Nakshatra != "" {
			nak = fmt.Sprintf("%s (%d)", p.Nakshatra, p.Pada)
		}
		b.WriteString(fmt.Sprintf("| %s %s | %s %s | %.2f° | %d | %+.1f° | %s | %s (%+d) | %s | %s |\n",
			p.Symbol, p.Name, p.SignSymbol, p.SignName, p.DegreeInSign, p.Decan, p.Declination, house, p.Dignity, p.AfetikaScore, nak, moveStr))
	}
	b.WriteString("\n")

	if len(res.Aspects) > 0 {
		b.WriteString("## Аспекты\n\n")
		b.WriteString("| Связь | Аспект | Группа | Орбис | Точность |\n")
		b.WriteString("|---|---|---|---|---|\n")
		for _, a := range res.Aspects {
			b.WriteString(fmt.Sprintf("| %s — %s | %s %s (%.0f°) | %s | %.2f° | %.1f%% |\n",
				a.BodyA, a.BodyB, a.Symbol, a.Name, a.Angle, a.Group, a.Orb, a.Exactness))
		}
		b.WriteString("\n")
	}

	if len(res.Patterns) > 0 {
		b.WriteString("## Фигуры аспектов\n\n")
		for _, pat := range res.Patterns {
			b.WriteString(fmt.Sprintf("- **%s** (%s): %s\n", pat.Name, strings.Join(pat.Points, ", "), pat.Description))
		}
		b.WriteString("\n")
	}

	if len(res.Stars) > 0 {
		b.WriteString("## Неподвижные звёзды\n\n")
		for _, st := range res.Stars {
			b.WriteString(fmt.Sprintf("- **%s (%s)** в соединении с %s %s (орбис %.2f°)\n",
				st.StarNameRu, st.StarName, st.BodySymbol, st.Body, st.Orb))
		}
		b.WriteString("\n")
	}

	if res.Hemispheres != nil {
		h := res.Hemispheres
		b.WriteString(fmt.Sprintf("## Полусферы\n\nВосток: %d · Запад: %d · Север: %d · Юг: %d\n\n", h.East, h.West, h.North, h.South))
	}

	if res.Shape != nil {
		b.WriteString(fmt.Sprintf("## Форма карты и доминанты\n\n- **Форма (Джонс):** %s (ведущая планета: %s, размах: %.1f°)\n", res.Shape.Name, res.Shape.Leading, res.Shape.Span))
		if res.Shape.Handle != "" {
			b.WriteString(fmt.Sprintf("- **Планета-«ручка»:** %s\n", res.Shape.Handle))
		}
	}
	if len(res.DominantPlanets) > 0 {
		var dp []string
		for _, p := range res.DominantPlanets {
			dp = append(dp, fmt.Sprintf("%s %s (%.1f)", p.Symbol, p.Name, p.Score))
		}
		b.WriteString("- **Доминантные планеты:** " + strings.Join(dp, ", ") + "\n")
	}
	if len(res.DominantSigns) > 0 {
		var ds []string
		for _, s := range res.DominantSigns {
			ds = append(ds, fmt.Sprintf("%s %s (%d%%)", s.Symbol, s.Sign, s.Percent))
		}
		b.WriteString("- **Доминантные знаки:** " + strings.Join(ds, ", ") + "\n")
	}
	if len(res.MutualReceptions) > 0 {
		b.WriteString("\n## Взаимные рецепции\n\n")
		for _, mr := range res.MutualReceptions {
			b.WriteString(fmt.Sprintf("- **%s** (%s) ⇄ **%s** (%s)\n", mr.BodyA, mr.SignA, mr.BodyB, mr.SignB))
		}
	}
	if len(res.DeclinationAspects) > 0 {
		b.WriteString("\n## Параллели и контрпараллели склонения\n\n")
		for _, da := range res.DeclinationAspects {
			b.WriteString(fmt.Sprintf("- %s — %s: **%s** (орбис %.2f°)\n", da.BodyA, da.BodyB, da.Type, da.Orb))
		}
	}
	if res.Vedic != nil {
		v := res.Vedic
		b.WriteString("\n## Ведический расчёт (Джйотиш)\n\n")
		b.WriteString(fmt.Sprintf("- **Накшатра Луны:** %s (пада %d, управитель — %s)\n", v.MoonNakshatra, v.MoonPada, v.MoonLord))
		b.WriteString(fmt.Sprintf("- **Вимшоттари Даша:** Махадаша **%s** (%s — %s), Антардаша **%s** (до %s)\n",
			v.Mahadasha, v.MahadashaStart, v.MahadashaEnd, v.Antardasha, v.AntardashaEnd))
		if v.AshtakootaMax > 0 {
			b.WriteString(fmt.Sprintf("- **Совместимость Аштакута:** %.1f / %.0f (%s)\n", v.AshtakootaScore, v.AshtakootaMax, v.AshtakootaVerdict))
		}
	}
	if res.HumanDesign != nil {
		hd := res.HumanDesign
		b.WriteString("\n## Дизайн Человека (64 ворота)\n\n")
		b.WriteString(fmt.Sprintf("- **Профиль:** %s · **Крест:** %s · **Дата Дизайна (−88°):** %s UTC\n\n", hd.Profile, hd.Cross, hd.DesignTime.UTC().Format("2006-01-02 15:04")))
		b.WriteString("| Тело | Личность (Ворота.Линия) | Дизайн (Ворота.Линия) |\n|---|---|---|\n")
		for i, pg := range hd.Personality {
			dg := hd.Design[i]
			b.WriteString(fmt.Sprintf("| %s %s | %d.%d | %d.%d |\n", pg.Symbol, pg.Body, pg.Gate, pg.Line, dg.Gate, dg.Line))
		}
	}

	return b.String()
}
