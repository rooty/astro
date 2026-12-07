package render

import (
	"fmt"
	"math"
	"strings"

	"astro-service/internal/domain"
)

// RenderDestinyMatrixSVG renders the 22-Arcana Matrix of Destiny octagram as a self-contained theme-aware SVG.
func RenderDestinyMatrixSVG(res domain.ChartResult) string {
	m := res.DestinyMatrix
	if m == nil {
		return ""
	}

	const size = 640.0
	const cx, cy = 320.0, 320.0
	const r = 230.0
	diag := r * math.Sqrt2 / 2.0

	// 8 main octagon vertices: A(0), E(10), B(20), F(30), C(40), G(50), D(60), H(70)
	type pt struct{ x, y float64 }
	corners := [8]pt{
		{cx - r, cy},           // 0: A (0 лет)
		{cx - diag, cy - diag}, // 1: E (10 лет)
		{cx, cy - r},           // 2: B (20 лет)
		{cx + diag, cy - diag}, // 3: F (30 лет)
		{cx + r, cy},           // 4: C (40 лет)
		{cx + diag, cy + diag}, // 5: G (50 лет)
		{cx, cy + r},           // 6: D (60 лет)
		{cx - diag, cy + diag}, // 7: H (70 лет)
	}
	cornerTitles := [8]string{
		"0 лет (День / Визитка)",
		"10 лет (Мужской род)",
		"20 лет (Месяц / Талант)",
		"30 лет (Женский род)",
		"40 лет (Год / Материя)",
		"50 лет (Мужской род)",
		"60 лет (Кармический хвост)",
		"70 лет (Женский род)",
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" class="astro-svg matrix-svg">`, size, size))
	b.WriteString(`<rect class="svg-bg" width="100%" height="100%" fill="#0f172a" rx="16"/>`)

	// Outer octagon perimeter
	var octPts []string
	for _, c := range corners {
		octPts = append(octPts, fmt.Sprintf("%.1f,%.1f", c.x, c.y))
	}
	b.WriteString(fmt.Sprintf(`<polygon class="svg-inner-bg svg-ring" points="%s" fill="#0b1220" stroke="#475569" stroke-width="1.5"/>`, strings.Join(octPts, " ")))

	// Direct Personal Square (A-B-C-D) and Diagonal Ancestral Square (E-F-G-H)
	b.WriteString(fmt.Sprintf(`<polygon class="svg-ring" points="%.1f,%.1f %.1f,%.1f %.1f,%.1f %.1f,%.1f" fill="none" stroke="#64748b" stroke-width="1.4"/>`,
		corners[0].x, corners[0].y, corners[2].x, corners[2].y, corners[4].x, corners[4].y, corners[6].x, corners[6].y))
	b.WriteString(fmt.Sprintf(`<polygon class="svg-ring" points="%.1f,%.1f %.1f,%.1f %.1f,%.1f %.1f,%.1f" fill="none" stroke="#475569" stroke-width="1.3"/>`,
		corners[1].x, corners[1].y, corners[3].x, corners[3].y, corners[5].x, corners[5].y, corners[7].x, corners[7].y))

	// Inner central circle
	b.WriteString(fmt.Sprintf(`<circle class="svg-ring" cx="%.0f" cy="%.0f" r="142" fill="none" stroke="#334155" stroke-width="1" stroke-dasharray="4 3"/>`, cx, cy))

	// Main axes & ancestral lines
	b.WriteString(fmt.Sprintf(`<line class="svg-ring" x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#475569" stroke-width="1.2"/>`, corners[0].x, corners[0].y, corners[4].x, corners[4].y))
	b.WriteString(fmt.Sprintf(`<line class="svg-ring" x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#475569" stroke-width="1.2"/>`, corners[2].x, corners[2].y, corners[6].x, corners[6].y))
	// Male ancestral line (blue) E -> G
	b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#3b82f6" stroke-width="1.6" stroke-opacity="0.7"/>`, corners[1].x, corners[1].y, corners[5].x, corners[5].y))
	// Female ancestral line (pink) H -> F
	b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#ec4899" stroke-width="1.6" stroke-opacity="0.7"/>`, corners[7].x, corners[7].y, corners[3].x, corners[3].y))

	// Labels for ancestral lines
	b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" fill="#60a5fa" font-size="9.5" text-anchor="middle" transform="rotate(45 %.1f %.1f)">Линия мужского рода</text>`, cx-74, cy-64, cx-74, cy-64))
	b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" fill="#f472b6" font-size="9.5" text-anchor="middle" transform="rotate(-45 %.1f %.1f)">Линия женского рода</text>`, cx+74, cy-64, cx+74, cy-64))

	// Love & Money diagonal: D2 (bottom inner) -> C2 (right inner)
	d2Pt := pt{cx, cy + r*0.50}
	c2Pt := pt{cx + r*0.50, cy}
	b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#f59e0b" stroke-width="1.6" stroke-dasharray="4 3"/>`, d2Pt.x, d2Pt.y, c2Pt.x, c2Pt.y))

	// Draw 64 perimeter age nodes (ticks + small numbers around octagon)
	for _, yn := range m.YearNodes {
		s := yn.Index / 8
		k := yn.Index % 8
		if k == 0 {
			continue // corner already drawn as big node
		}
		p0 := corners[s]
		p1 := corners[(s+1)%8]
		t := float64(k) / 8.0
		bx := p0.x + (p1.x-p0.x)*t
		by := p0.y + (p1.y-p0.y)*t
		// Outward unit normal from center
		vx, vy := bx-cx, by-cy
		vlen := math.Hypot(vx, vy)
		ux, uy := vx/vlen, vy/vlen

		isActive := yn.Index == m.ActiveNodeIndex
		isHalf := k == 4
		tickR := 2.4
		dotFill := "#64748b"
		if isHalf {
			tickR = 3.5
			dotFill = "#94a3b8"
		}
		if isActive {
			tickR = 6.0
			dotFill = "#f59e0b"
			b.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="10" fill="none" stroke="#f59e0b" stroke-width="1.5" stroke-opacity="0.85"/>`, bx, by))
		}
		b.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="%.1f" fill="%s"><title>Возраст %s лет — Энергия %d</title></circle>`, bx, by, tickR, dotFill, yn.Label, yn.Arcana))

		lx := bx + ux*16.0
		ly := by + uy*16.0
		fontSize := "8.5"
		lblClass := "svg-muted"
		if isActive {
			fontSize = "11"
			lblClass = "svg-label"
		} else if isHalf {
			fontSize = "9.5"
		}
		b.WriteString(fmt.Sprintf(`<text class="%s" x="%.1f" y="%.1f" fill="#94a3b8" font-size="%s" font-weight="%s" text-anchor="middle" dominant-baseline="central"><title>%s лет: %d</title>%d</text>`,
			lblClass, lx, ly, fontSize, map[bool]string{true: "700", false: "500"}[isActive || isHalf], yn.Label, yn.Arcana, yn.Arcana))
		if isHalf || isActive {
			ax := bx + ux*28.0
			ay := by + uy*28.0
			b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="%.1f" y="%.1f" fill="#64748b" font-size="7.5" text-anchor="middle" dominant-baseline="central">%s л</text>`, ax, ay, yn.Label))
		}
	}

	drawNode := func(x, y, rad float64, stroke, fill string, val int, title, badge string) {
		b.WriteString(fmt.Sprintf(`<circle class="svg-planet-bg" cx="%.1f" cy="%.1f" r="%.1f" fill="%s" stroke="%s" stroke-width="2.4"><title>%s: %d</title></circle>`, x, y, rad, fill, stroke, title, val))
		fSize := rad * 0.85
		if fSize < 10 {
			fSize = 10
		}
		b.WriteString(fmt.Sprintf(`<text class="svg-planet-text" x="%.1f" y="%.1f" fill="#f8fafc" font-size="%.1f" font-weight="700" text-anchor="middle" dominant-baseline="central"><title>%s: %d</title>%d</text>`, x, y, fSize, title, val, val))
		if badge != "" {
			b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" fill="#f8fafc" font-size="11" text-anchor="middle">%s</text>`, x+rad*0.8, y-rad*0.7, badge))
		}
	}

	// Draw 8 main octagon corners + age labels outside
	cornerVals := [8]int{m.A, m.E, m.B, m.F, m.C, m.G, m.D, m.H}
	cornerStrokes := [8]string{"#9333ea", "#64748b", "#9333ea", "#64748b", "#dc2626", "#64748b", "#dc2626", "#64748b"}
	for i, c := range corners {
		rad := 22.0
		if i%2 == 1 {
			rad = 19.0
		}
		drawNode(c.x, c.y, rad, cornerStrokes[i], "#0f172a", cornerVals[i], cornerTitles[i], "")
		vx, vy := c.x-cx, c.y-cy
		vlen := math.Hypot(vx, vy)
		ax := c.x + (vx/vlen)*36.0
		ay := c.y + (vy/vlen)*36.0
		b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="%.1f" y="%.1f" fill="#94a3b8" font-size="10" font-weight="600" text-anchor="middle" dominant-baseline="central">%d лет</text>`, ax, ay, i*10))
	}

	// Inner rays: Left (A1, A2, A3), Top (B1, B2, B3), Right (C1, C2), Bottom (D1, D2)
	drawNode(cx-r*0.74, cy, 16, "#2563eb", "#0f172a", m.A1, "Аджна физика (Детско-родительская карма)", "")
	drawNode(cx-r*0.50, cy, 14.5, "#06b6d4", "#0f172a", m.A2, "Вишудха физика", "")
	drawNode(cx-r*0.27, cy, 13.5, "#16a34a", "#0f172a", m.A3, "Анахата физика", "")

	drawNode(cx, cy-r*0.74, 16, "#2563eb", "#0f172a", m.B1, "Аджна энергия (Талант)", "")
	drawNode(cx, cy-r*0.50, 14.5, "#06b6d4", "#0f172a", m.B2, "Вишудха энергия (Талант)", "")
	drawNode(cx, cy-r*0.27, 13.5, "#16a34a", "#0f172a", m.B3, "Анахата энергия", "")

	drawNode(cx+r*0.74, cy, 14.5, "#dc2626", "#0f172a", m.C1, "Материальная карма", "")
	drawNode(c2Pt.x, c2Pt.y, 16, "#f97316", "#0f172a", m.C2, "Л — Вход в денежный канал", "")

	drawNode(cx, cy+r*0.74, 14.5, "#dc2626", "#0f172a", m.D1, "Кармический хвост (середина)", "")
	drawNode(d2Pt.x, d2Pt.y, 16, "#f97316", "#0f172a", m.D2, "К — Вход в отношения / Кармический хвост", "")

	// Love & Money diagonal nodes: LoveN (❤️), BalanceM, MoneyO ($)
	lovePt := pt{d2Pt.x + (c2Pt.x-d2Pt.x)*0.28, d2Pt.y + (c2Pt.y-d2Pt.y)*0.28}
	balPt := pt{(d2Pt.x + c2Pt.x) / 2.0, (d2Pt.y + c2Pt.y) / 2.0}
	moneyPt := pt{d2Pt.x + (c2Pt.x-d2Pt.x)*0.72, d2Pt.y + (c2Pt.y-d2Pt.y)*0.72}
	drawNode(lovePt.x, lovePt.y, 13.5, "#ec4899", "#0f172a", m.LoveN, "Н — Канал отношений", "❤️")
	drawNode(balPt.x, balPt.y, 13.5, "#f59e0b", "#0f172a", m.BalanceM, "М — Точка баланса любви и денег", "")
	drawNode(moneyPt.x, moneyPt.y, 13.5, "#22c55e", "#0f172a", m.MoneyO, "О — Денежный канал", "$")

	// Ancestral diagonal inner nodes
	drawNode(cx-diag*0.66, cy-diag*0.66, 12.5, "#64748b", "#0f172a", m.E1, "Мужской род (верх)", "")
	drawNode(cx-diag*0.42, cy-diag*0.42, 12, "#64748b", "#0f172a", m.E2, "Мужской род (к центру)", "")
	drawNode(cx+diag*0.66, cy-diag*0.66, 12.5, "#64748b", "#0f172a", m.F1, "Женский род (верх)", "")
	drawNode(cx+diag*0.42, cy-diag*0.42, 12, "#64748b", "#0f172a", m.F2, "Женский род (к центру)", "")
	drawNode(cx+diag*0.66, cy+diag*0.66, 12.5, "#64748b", "#0f172a", m.G1, "Мужской род (низ)", "")
	drawNode(cx+diag*0.42, cy+diag*0.42, 12, "#64748b", "#0f172a", m.G2, "Мужской род (к центру)", "")
	drawNode(cx-diag*0.66, cy+diag*0.66, 12.5, "#64748b", "#0f172a", m.H1, "Женский род (низ)", "")
	drawNode(cx-diag*0.42, cy+diag*0.42, 12, "#64748b", "#0f172a", m.H2, "Женский род (к центру)", "")

	// Comfort Zone center (Д)
	drawNode(cx, cy, 25, "#eab308", "#0f172a", m.Center, "Д — Зона комфорта (Манипура)", "")
	b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="%.0f" y="%.0f" fill="#94a3b8" font-size="9" text-anchor="middle">Зона комфорта</text>`, cx, cy+36))

	// Legend footer
	b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="20" y="618" fill="#94a3b8" font-size="10">Возраст события: %d л · Тройка периода: %d — %d (+40л) — %d · Сила рода: %d</text>`,
		m.EventAge, m.PeriodE1, m.PeriodE2, m.PeriodE3, m.AncestralPower))
	b.WriteString(`</svg>`)
	return b.String()
}
