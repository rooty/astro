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
	b.WriteString("| Тело | Знак | Градус | Дом | Афетика | Ретро |\n")
	b.WriteString("|---|---|---|---|---|---|\n")
	for _, p := range res.Positions {
		house := "—"
		if p.House > 0 {
			house = fmt.Sprintf("%d", p.House)
		}
		retro := ""
		if p.Retrograde {
			retro = "℞"
		}
		b.WriteString(fmt.Sprintf("| %s %s | %s %s | %.2f° | %s | %s (%+d) | %s |\n",
			p.Symbol, p.Name, p.SignSymbol, p.SignName, p.DegreeInSign, house, p.Dignity, p.AfetikaScore, retro))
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
		b.WriteString(fmt.Sprintf("## Полусферы\n\nВосток: %d · Запад: %d · Север: %d · Юг: %d\n", h.East, h.West, h.North, h.South))
	}

	return b.String()
}
