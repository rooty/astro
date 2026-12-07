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
	if m := res.DestinyMatrix; m != nil {
		b.WriteString("\n## Матрица судьбы (22 Аркана)\n\n")
		b.WriteString(fmt.Sprintf("- **Личный квадрат (А/Б/В/Г) и Центр (Д):** %d / %d / %d / %d · Зона комфорта: **%d**\n", m.A, m.B, m.C, m.D, m.Center))
		b.WriteString(fmt.Sprintf("- **Родовой квадрат (Е/Ж/И/З):** %d / %d / %d / %d · **Сила рода:** %d · **Код внутренней силы:** %s\n", m.E, m.F, m.G, m.H, m.AncestralPower, m.InnerPowerCode))
		b.WriteString(fmt.Sprintf("- **Канал отношений (❤️):** %d — %d — %d · **Денежный канал ($):** %d — %d — %d\n", m.D2, m.LoveN, m.BalanceM, m.C2, m.MoneyO, m.BalanceM))
		b.WriteString(fmt.Sprintf("- **Кармический хвост:** %d — %d — %d\n", m.D2, m.D1, m.D))
		b.WriteString(fmt.Sprintf("- **Предназначения:** Личное (20–40) **%d** (Небо %d / Земля %d) · Социальное (40–60) **%d** (М %d / Ж %d) · Духовное (60+) **%d** · Планетарное **%d**\n",
			m.Purpose1, m.Sky, m.Earth, m.Purpose2, m.MaleLine, m.FemaleLine, m.Purpose3, m.Purpose4))
		b.WriteString(fmt.Sprintf("- **Прогноз на возраст %d лет:** тройка периода **%d — %d (+40л) — %d** · Личный год/мес/день: **%d / %d / %d**\n\n",
			m.EventAge, m.PeriodE1, m.PeriodE2, m.PeriodE3, m.PersonalYearArc, m.PersonalMonthArc, m.PersonalDayArc))
		b.WriteString("### Карта здоровья (7 чакр)\n\n")
		b.WriteString("| Чакра | Физика | Энергия | Эмоции | Сфера |\n|---|---:|---:|---:|---|\n")
		for _, ch := range m.Chakras {
			b.WriteString(fmt.Sprintf("| %d. %s | %d | %d | %d | %s |\n", ch.Number, ch.Name, ch.Physics, ch.Energy, ch.Emotions, ch.Theme))
		}
		b.WriteString(fmt.Sprintf("| **Итого** | **%d** | **%d** | **%d** | |\n", m.TotalPhysics, m.TotalEnergy, m.TotalEmotions))
		if len(m.CompatContexts) > 0 {
			b.WriteString("\n### Контексты совместимости\n\n")
			for _, cc := range m.CompatContexts {
				b.WriteString(fmt.Sprintf("- **%s (%s):** %s\n", cc.Title, cc.Triplet, cc.Summary))
			}
		}
	}
	if ac := res.Astrocarto; ac != nil {
		b.WriteString("\n## Астрокартография (Города силы)\n\n")
		for _, c := range ac.TopCities {
			b.WriteString(fmt.Sprintf("- **%s (%s)** — %s %s (орбис %.2f°): %s\n", c.City, c.Country, c.Symbol, c.Body, c.Orb, c.Theme))
		}
	}
	if bz := res.BaZi; bz != nil {
		b.WriteString("\n## Ба Цзы (4 Столпа Судьбы и У-Син)\n\n")
		b.WriteString(fmt.Sprintf("- **Господин Дня:** %s\n", bz.DayMaster))
		b.WriteString("| Столп | Небесный ствол | Земная ветвь |\n|---|---|---|\n")
		for _, p := range bz.Pillars {
			b.WriteString(fmt.Sprintf("| %s | %s (%s %s) | %s (%s, %s) |\n", p.Label, p.Stem, p.StemElement, p.StemPolarity, p.Branch, p.BranchAnimal, p.BranchElement))
		}
		b.WriteString(fmt.Sprintf("\n- **У-Син:** Дерево %d · Огонь %d · Земля %d · Металл %d · Вода %d\n",
			bz.WuXing["Дерево"], bz.WuXing["Огонь"], bz.WuXing["Земля"], bz.WuXing["Металл"], bz.WuXing["Вода"]))
	}
	if py := res.Pythagoras; py != nil {
		b.WriteString("\n## Квадрат Пифагора\n\n")
		b.WriteString(fmt.Sprintf("- **Число жизненного пути:** %d · **Рабочие числа:** %d, %d, %d, %d\n",
			py.LifePath, py.WorkingNumbers[0], py.WorkingNumbers[1], py.WorkingNumbers[2], py.WorkingNumbers[3]))
		if py.NameSummary != "" {
			b.WriteString("- " + py.NameSummary + "\n")
		}
		for _, c := range py.Cells {
			b.WriteString(fmt.Sprintf("- **%d (%s):** %s\n", c.Digit, c.Title, c.Value))
		}
	}

	return b.String()
}
