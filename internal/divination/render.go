package divination

import (
	"fmt"
	"html"
	"strings"
)

// RenderDivinationSVG generates a theme-aware SVG diagram for Tarot, Runes, I-Ching, or AstroDice.
func RenderDivinationSVG(res DivinationResult) string {
	switch res.System {
	case "iching":
		return renderIChingSVG(res)
	case "runes":
		return renderRunesSVG(res)
	case "astrodice":
		return renderAstroDiceSVG(res)
	case "geomancy":
		return renderGeomancySVG(res)
	default:
		return renderTarotSVG(res)
	}
}

func renderTarotSVG(res DivinationResult) string {
	n := len(res.Items)
	if n == 0 {
		return ""
	}
	const cardW = 112.0
	const cardH = 158.0
	const gap = 16.0

	cols := n
	if cols > 5 {
		cols = 5
	}
	rows := (n + cols - 1) / cols
	width := 28.0*2 + float64(cols)*cardW + float64(cols-1)*gap
	height := 56.0 + float64(rows)*cardH + float64(rows-1)*gap + 24.0

	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" class="astro-svg divination-svg">`, width, height))
	b.WriteString(`<rect class="svg-bg" width="100%" height="100%" fill="#0f172a" rx="16"/>`)
	b.WriteString(fmt.Sprintf(`<text class="svg-label" x="28" y="34" fill="#f8fafc" font-size="14" font-weight="600">%s</text>`, html.EscapeString(res.SpreadName)))

	for i, it := range res.Items {
		r := i / cols
		c := i % cols
		x := 28.0 + float64(c)*(cardW+gap)
		y := 52.0 + float64(r)*(cardH+gap)
		stroke := "#38bdf8"
		if it.Reversed {
			stroke = "#fb7185"
		}
		b.WriteString(fmt.Sprintf(`<rect class="svg-inner-bg" x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="12" fill="#0b1220" stroke="%s" stroke-width="1.8"/>`, x, y, cardW, cardH, stroke))
		b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="%.1f" y="%.1f" fill="#94a3b8" font-size="9.5" text-anchor="middle">%s</text>`, x+cardW/2, y+18, html.EscapeString(truncateRunes(it.PositionName, 17))))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" font-size="34" text-anchor="middle" dominant-baseline="central">%s</text>`, x+cardW/2, y+68, html.EscapeString(it.Symbol)))
		b.WriteString(fmt.Sprintf(`<text class="svg-label" x="%.1f" y="%.1f" fill="#f8fafc" font-size="10.5" font-weight="700" text-anchor="middle">%s</text>`, x+cardW/2, y+116, html.EscapeString(truncateRunes(it.Name, 16))))
		sub := it.Element
		if it.Reversed {
			sub = "↻ Перевёрнута"
		}
		b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="%.1f" y="%.1f" fill="#94a3b8" font-size="9" text-anchor="middle">%s</text>`, x+cardW/2, y+136, html.EscapeString(sub)))
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func renderRunesSVG(res DivinationResult) string {
	n := len(res.Items)
	if n == 0 {
		return ""
	}
	const stoneW = 114.0
	const stoneH = 142.0
	const gap = 16.0
	cols := n
	if cols > 5 {
		cols = 5
	}
	rows := (n + cols - 1) / cols
	width := 28.0*2 + float64(cols)*stoneW + float64(cols-1)*gap
	height := 56.0 + float64(rows)*stoneH + float64(rows-1)*gap + 24.0

	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" class="astro-svg divination-svg">`, width, height))
	b.WriteString(`<rect class="svg-bg" width="100%" height="100%" fill="#0f172a" rx="16"/>`)
	b.WriteString(fmt.Sprintf(`<text class="svg-label" x="28" y="34" fill="#f8fafc" font-size="14" font-weight="600">%s</text>`, html.EscapeString(res.SpreadName)))

	for i, it := range res.Items {
		r := i / cols
		c := i % cols
		x := 28.0 + float64(c)*(stoneW+gap)
		y := 52.0 + float64(r)*(stoneH+gap)
		stroke := "#f59e0b"
		if it.Reversed {
			stroke = "#fb7185"
		}
		b.WriteString(fmt.Sprintf(`<rect class="svg-inner-bg" x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="22" fill="#0b1220" stroke="%s" stroke-width="2"/>`, x, y, stoneW, stoneH, stroke))
		b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="%.1f" y="%.1f" fill="#94a3b8" font-size="9.5" text-anchor="middle">%s</text>`, x+stoneW/2, y+20, html.EscapeString(truncateRunes(it.PositionName, 17))))

		transform := ""
		if it.Reversed {
			transform = fmt.Sprintf(` transform="rotate(180 %.1f %.1f)"`, x+stoneW/2, y+68)
		}
		b.WriteString(fmt.Sprintf(`<text class="svg-planet-text" x="%.1f" y="%.1f" fill="#f8fafc" font-size="40" font-weight="700" text-anchor="middle" dominant-baseline="central"%s>%s</text>`, x+stoneW/2, y+68, transform, html.EscapeString(it.Symbol)))
		b.WriteString(fmt.Sprintf(`<text class="svg-label" x="%.1f" y="%.1f" fill="#f8fafc" font-size="10.5" font-weight="700" text-anchor="middle">%s</text>`, x+stoneW/2, y+110, html.EscapeString(truncateRunes(it.Name, 16))))
		if it.Reversed {
			b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" fill="#fb7185" font-size="9" text-anchor="middle">↻ Перевёрнута</text>`, x+stoneW/2, y+127))
		} else {
			b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="%.1f" y="%.1f" fill="#94a3b8" font-size="9" text-anchor="middle">%s</text>`, x+stoneW/2, y+127, html.EscapeString(it.Element)))
		}
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func renderIChingSVG(res DivinationResult) string {
	ic := res.IChing
	if ic == nil {
		return ""
	}
	width := 560.0
	height := 280.0
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" class="astro-svg divination-svg">`, width, height))
	b.WriteString(`<rect class="svg-bg" width="100%" height="100%" fill="#0f172a" rx="16"/>`)
	b.WriteString(`<text class="svg-label" x="24" y="34" fill="#f8fafc" font-size="14" font-weight="600">Книга Перемен И-Цзин</text>`)

	drawHex := func(ox, oy float64, title string, lines []IChingLine, transformed bool) {
		b.WriteString(fmt.Sprintf(`<text class="svg-label" x="%.0f" y="%.0f" fill="#f8fafc" font-size="12" font-weight="700" text-anchor="middle">%s</text>`, ox+75, oy-12, html.EscapeString(title)))
		for idx, ln := range lines {
			// Draw bottom (idx 0) at bottom, top (idx 5) at top
			y := oy + float64(5-idx)*28.0
			yang := ln.Yang
			if transformed && ln.Changing {
				yang = !yang
			}
			color := "#38bdf8"
			if ln.Changing {
				color = "#f59e0b"
			}
			if yang {
				b.WriteString(fmt.Sprintf(`<rect x="%.0f" y="%.0f" width="150" height="12" rx="3" fill="%s"/>`, ox, y, color))
			} else {
				b.WriteString(fmt.Sprintf(`<rect x="%.0f" y="%.0f" width="64" height="12" rx="3" fill="%s"/>`, ox, y, color))
				b.WriteString(fmt.Sprintf(`<rect x="%.0f" y="%.0f" width="64" height="12" rx="3" fill="%s"/>`, ox+86, y, color))
			}
			if !transformed && ln.Changing {
				mark := "○"
				if ln.Yang {
					mark = "×"
				}
				b.WriteString(fmt.Sprintf(`<text x="%.0f" y="%.0f" fill="#f59e0b" font-size="13" font-weight="700" dominant-baseline="central">%s</text>`, ox+160, y+6, mark))
			}
		}
	}

	if ic.HasChanging {
		drawHex(54, 78, fmt.Sprintf("#%d %s", ic.PrimaryNumber, ic.PrimaryName), ic.Lines, false)
		b.WriteString(`<text class="svg-muted" x="275" y="156" fill="#94a3b8" font-size="24" text-anchor="middle">→</text>`)
		drawHex(330, 78, fmt.Sprintf("#%d %s", ic.TransformedNumber, ic.TransformedName), ic.Lines, true)
	} else {
		drawHex(205, 78, fmt.Sprintf("#%d %s", ic.PrimaryNumber, ic.PrimaryName), ic.Lines, false)
	}

	b.WriteString(`</svg>`)
	return b.String()
}

func renderAstroDiceSVG(res DivinationResult) string {
	if len(res.Items) != 3 {
		return ""
	}
	const width = 560.0
	const height = 220.0
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" class="astro-svg divination-svg">`, width, height))
	b.WriteString(`<rect class="svg-bg" width="100%" height="100%" fill="#0f172a" rx="16"/>`)
	b.WriteString(`<text class="svg-label" x="24" y="34" fill="#f8fafc" font-size="14" font-weight="600">Астрологические кубики (AstroDice)</text>`)

	colors := []string{"#38bdf8", "#a855f7", "#22c55e"}
	for i, it := range res.Items {
		cx := 105.0 + float64(i)*175.0
		cy := 122.0
		b.WriteString(fmt.Sprintf(`<circle class="svg-inner-bg" cx="%.0f" cy="%.0f" r="54" fill="#0b1220" stroke="%s" stroke-width="2.4"/>`, cx, cy, colors[i]))
		b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="%.0f" y="%.0f" fill="#94a3b8" font-size="10" text-anchor="middle">%s</text>`, cx, cy-64, html.EscapeString(it.PositionName)))
		b.WriteString(fmt.Sprintf(`<text class="svg-planet-text" x="%.0f" y="%.0f" fill="#f8fafc" font-size="30" font-weight="700" text-anchor="middle" dominant-baseline="central">%s</text>`, cx, cy-8, html.EscapeString(it.Symbol)))
		b.WriteString(fmt.Sprintf(`<text class="svg-label" x="%.0f" y="%.0f" fill="#f8fafc" font-size="11" font-weight="600" text-anchor="middle">%s</text>`, cx, cy+26, html.EscapeString(truncateRunes(it.Name, 16))))
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func renderGeomancySVG(res DivinationResult) string {
	if len(res.Items) == 0 {
		return ""
	}
	const width = 680.0
	const height = 320.0
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" class="astro-svg divination-svg">`, width, height))
	b.WriteString(`<rect class="svg-bg" width="100%" height="100%" fill="#0f172a" rx="16"/>`)
	b.WriteString(`<text class="svg-label" x="24" y="30" fill="#f8fafc" font-size="14" font-weight="600">Геомантический щит (15 фигур)</text>`)

	drawBox := func(idx int, x, y, w, h float64, accent string) {
		if idx >= len(res.Items) {
			return
		}
		it := res.Items[idx]
		b.WriteString(fmt.Sprintf(`<rect class="svg-inner-bg" x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="8" fill="#0b1220" stroke="%s" stroke-width="1.4"/>`, x, y, w, h, accent))
		b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="%.1f" y="%.1f" fill="#94a3b8" font-size="8.5" text-anchor="middle">%s</text>`, x+w/2, y+13, html.EscapeString(truncateRunes(it.PositionName, 14))))
		b.WriteString(fmt.Sprintf(`<text class="svg-label" x="%.1f" y="%.1f" fill="#f8fafc" font-size="10" font-weight="700" text-anchor="middle">%s</text>`, x+w/2, y+29, html.EscapeString(truncateRunes(it.Name, 13))))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" fill="%s" font-size="10" text-anchor="middle">%s</text>`, x+w/2, y+44, accent, html.EscapeString(it.Symbol)))
	}

	// Row 1: 4 Mothers + 4 Daughters (indices 0..7, right to left traditionally, or left to right for clarity)
	for i := 0; i < 8; i++ {
		drawBox(i, 20+float64(i)*80, 44, 74, 54, "#38bdf8")
	}
	// Row 2: 4 Nephews (indices 8..11)
	for i := 0; i < 4; i++ {
		drawBox(8+i, 40+float64(i)*156, 112, 140, 54, "#a855f7")
	}
	// Row 3: 2 Witnesses (indices 12..13)
	drawBox(12, 118, 180, 190, 54, "#f59e0b")
	drawBox(13, 372, 180, 190, 54, "#f59e0b")
	// Row 4: Judge (index 14)
	drawBox(14, 240, 248, 200, 56, "#22c55e")

	b.WriteString(`</svg>`)
	return b.String()
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max-1]) + "…"
}

// RenderDivinationMarkdown formats a DivinationResult as Markdown for notes or AI analysis.
func RenderDivinationMarkdown(res DivinationResult) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# Гадание: %s (%s)\n\n", res.SystemName, res.SpreadName))
	if res.Question != "" {
		b.WriteString(fmt.Sprintf("- **Вопрос:** %s\n", res.Question))
	}
	b.WriteString(fmt.Sprintf("- **Дата (UTC):** %s\n", res.CreatedAt.UTC().Format("2006-01-02 15:04")))
	b.WriteString(fmt.Sprintf("- **Фон неба:** %s\n\n", res.Sky.Note))

	if len(res.Items) > 0 {
		b.WriteString("## Выпавшие позиции\n\n")
		for _, it := range res.Items {
			rev := ""
			if it.Reversed {
				rev = " *(перевёрнутая)*"
			}
			b.WriteString(fmt.Sprintf("### %d. %s — %s %s%s\n", it.Position, it.PositionName, it.Symbol, it.Name, rev))
			b.WriteString(fmt.Sprintf("- *Позиция:* %s\n", it.PositionMeaning))
			b.WriteString(fmt.Sprintf("- *Ключевые слова:* %s\n", it.Keywords))
			b.WriteString(fmt.Sprintf("- *Толкование:* %s\n", it.Meaning))
			b.WriteString(fmt.Sprintf("- *Совет:* %s\n\n", it.Advice))
		}
	}

	if ic := res.IChing; ic != nil {
		b.WriteString(fmt.Sprintf("## Гексаграмма #%d %s %s\n\n", ic.PrimaryNumber, ic.PrimarySymbol, ic.PrimaryName))
		b.WriteString(fmt.Sprintf("- **Суть:** %s\n", ic.PrimarySummary))
		b.WriteString(fmt.Sprintf("- **Совет:** %s\n", ic.PrimaryAdvice))
		if ic.NuclearNumber > 0 {
			b.WriteString(fmt.Sprintf("- **Ядерная (скрытая) гексаграмма #%d %s %s:** %s\n", ic.NuclearNumber, ic.NuclearSymbol, ic.NuclearName, ic.NuclearSummary))
		}
		if ic.HasChanging {
			b.WriteString(fmt.Sprintf("- **Переход в гексаграмму #%d %s %s:** %s\n", ic.TransformedNumber, ic.TransformedSymbol, ic.TransformedName, ic.TransformedSummary))
		}
		b.WriteString("\n### Линии (снизу вверх)\n\n")
		for _, ln := range ic.Lines {
			b.WriteString(fmt.Sprintf("- Линия %d: %s\n", ln.Number, ln.Label))
		}
		b.WriteString("\n")
	}

	if res.Quintessence != "" {
		b.WriteString(fmt.Sprintf("- **Квинтэссенция расклада:** %s\n", res.Quintessence))
	}
	if res.RuneFormula != "" {
		b.WriteString(fmt.Sprintf("- **Руническая формула:** %s\n", res.RuneFormula))
	}
	if res.BottomCard != nil {
		b.WriteString(fmt.Sprintf("- **Дно колоды:** %s %s — %s\n", res.BottomCard.Symbol, res.BottomCard.Name, res.BottomCard.Meaning))
	}
	for _, pat := range res.Patterns {
		b.WriteString(fmt.Sprintf("- **Паттерн:** %s\n", pat))
	}
	b.WriteString(fmt.Sprintf("\n## Синтез\n\n%s\n", res.Synthesis))
	return b.String()
}
