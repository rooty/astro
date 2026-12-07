package render

import (
	"fmt"
	"html"
	"strings"

	"astro-service/internal/domain"
)

// RenderAstrocartoSVG renders a theme-aware Equirectangular SVG world map with planetary MC/IC/ASC/DSC lines
// and top matching Cities of Power.
func RenderAstrocartoSVG(res domain.ChartResult) string {
	ac := res.Astrocarto
	if ac == nil {
		return ""
	}
	const w = 720.0
	const h = 380.0
	const padX = 24.0
	const padY = 44.0
	const mapW = w - 2*padX
	const mapH = h - padY - 26.0

	proj := func(lon, lat float64) (float64, float64) {
		x := padX + ((lon+180.0)/360.0)*mapW
		y := padY + ((90.0-lat)/180.0)*mapH
		return x, y
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" class="astro-svg astrocarto-svg">`, w, h))
	b.WriteString(`<rect class="svg-bg" width="100%" height="100%" fill="#0f172a" rx="16"/>`)
	b.WriteString(`<text class="svg-label" x="24" y="28" fill="#f8fafc" font-size="14" font-weight="600">Астрокартография: линии планет (MC / IC / ASC / DSC) и Города силы</text>`)
	b.WriteString(fmt.Sprintf(`<rect class="svg-inner-bg svg-ring" x="%.0f" y="%.0f" width="%.0f" height="%.0f" rx="8" fill="#0b1220" stroke="#334155" stroke-width="1.2"/>`, padX, padY, mapW, mapH))

	// Equator & Prime Meridian graticule
	eqX1, eqY := proj(-180, 0)
	eqX2, _ := proj(180, 0)
	b.WriteString(fmt.Sprintf(`<line class="svg-ring" x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#334155" stroke-width="0.9" stroke-dasharray="4 4"/>`, eqX1, eqY, eqX2, eqY))
	pmX, pmY1 := proj(0, 90)
	_, pmY2 := proj(0, -90)
	b.WriteString(fmt.Sprintf(`<line class="svg-ring" x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#334155" stroke-width="0.9" stroke-dasharray="4 4"/>`, pmX, pmY1, pmX, pmY2))

	// Simplified continent silhouettes (Equirectangular approximations)
	continents := [][][2]float64{
		// North America
		{{-165, 65}, {-130, 70}, {-95, 68}, {-55, 52}, {-78, 25}, {-95, 18}, {-105, 22}, {-125, 48}, {-165, 65}},
		// South America
		{{-80, 10}, {-60, 10}, {-35, -6}, {-40, -24}, {-68, -54}, {-75, -45}, {-81, -5}, {-80, 10}},
		// Europe
		{{-10, 36}, {0, 43}, {-5, 50}, {10, 58}, {28, 70}, {60, 68}, {50, 45}, {28, 41}, {12, 42}, {-10, 36}},
		// Africa
		{{-17, 15}, {-6, 36}, {32, 31}, {51, 12}, {40, -15}, {20, -35}, {12, -18}, {8, 4}, {-17, 15}},
		// Asia
		{{45, 42}, {60, 68}, {140, 70}, {175, 65}, {142, 42}, {122, 24}, {105, 10}, {78, 8}, {62, 25}, {45, 42}},
		// Australia
		{{114, -22}, {130, -12}, {153, -28}, {147, -38}, {115, -34}, {114, -22}},
	}
	for _, poly := range continents {
		var pts []string
		for _, p := range poly {
			x, y := proj(p[0], p[1])
			pts = append(pts, fmt.Sprintf("%.1f,%.1f", x, y))
		}
		b.WriteString(fmt.Sprintf(`<polygon class="svg-bar-track" points="%s" fill="#1e293b" fill-opacity="0.72" stroke="#334155" stroke-width="0.8"/>`, strings.Join(pts, " ")))
	}

	// Planetary lines (break segments that wrap across +/-180 deg)
	for _, ln := range ac.Lines {
		dash := ""
		if ln.Angle == "IC" || ln.Angle == "DSC" {
			dash = ` stroke-dasharray="4 3"`
		}
		for i := 1; i < len(ln.Points); i++ {
			p0, p1 := ln.Points[i-1], ln.Points[i]
			if absDiff(p0[0], p1[0]) > 120 {
				continue
			}
			x1, y1 := proj(p0[0], p0[1])
			x2, y2 := proj(p1[0], p1[1])
			b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="1.35" stroke-opacity="0.82"%s><title>%s %s (%s)</title></line>`,
				x1, y1, x2, y2, ln.Color, dash, html.EscapeString(ln.Symbol), html.EscapeString(ln.Body), html.EscapeString(ln.Angle)))
		}
	}

	// Top city pins (up to 8 on map)
	seenCity := map[string]bool{}
	shown := 0
	for _, c := range ac.TopCities {
		if seenCity[c.City] {
			continue
		}
		seenCity[c.City] = true
		shown++
		if shown > 8 {
			break
		}
		cx, cy := proj(c.Lon, c.Lat)
		b.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="4.5" fill="#f59e0b" stroke="#0f172a" stroke-width="1.2"><title>%s (%s %s, %.2f°)</title></circle>`,
			cx, cy, html.EscapeString(c.City), html.EscapeString(c.Body), html.EscapeString(c.Angle), c.Orb))
		b.WriteString(fmt.Sprintf(`<text class="svg-label" x="%.1f" y="%.1f" fill="#f8fafc" font-size="8.5" font-weight="600">%s</text>`, cx+6, cy+3, html.EscapeString(c.City)))
	}

	b.WriteString(`</svg>`)
	return b.String()
}

func absDiff(a, b float64) float64 {
	if a > b {
		return a - b
	}
	return b - a
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max-1]) + "…"
}

// RenderBaZiSVG renders a theme-aware SVG of the Four Pillars of Destiny and Wu Xing 5-Element bars.
func RenderBaZiSVG(res domain.ChartResult) string {
	bz := res.BaZi
	if bz == nil {
		return ""
	}
	const w = 580.0
	const h = 300.0
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" class="astro-svg bazi-svg">`, w, h))
	b.WriteString(`<rect class="svg-bg" width="100%" height="100%" fill="#0f172a" rx="16"/>`)
	b.WriteString(fmt.Sprintf(`<text class="svg-label" x="22" y="30" fill="#f8fafc" font-size="14" font-weight="600">Ба Цзы: 4 Столпа Судьбы · %s</text>`, html.EscapeString(bz.DayMaster)))

	elemColor := map[string]string{
		"Дерево": "#22c55e",
		"Огонь":  "#ef4444",
		"Земля":  "#eab308",
		"Металл": "#94a3b8",
		"Вода":   "#38bdf8",
	}

	// Draw Pillars
	cardW := 122.0
	gap := 14.0
	for i, p := range bz.Pillars {
		x := 22.0 + float64(i)*(cardW+gap)
		y := 46.0
		b.WriteString(fmt.Sprintf(`<rect class="svg-inner-bg svg-ring" x="%.1f" y="%.1f" width="%.1f" height="118" rx="10" fill="#0b1220" stroke="#334155" stroke-width="1.3"/>`, x, y, cardW))
		b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="%.1f" y="%.1f" fill="#94a3b8" font-size="10" font-weight="600" text-anchor="middle">%s</text>`, x+cardW/2, y+18, html.EscapeString(p.Label)))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" fill="%s" font-size="16" font-weight="700" text-anchor="middle">%s</text>`, x+cardW/2, y+46, elemColor[p.StemElement], html.EscapeString(p.Stem)))
		b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="%.1f" y="%.1f" fill="#94a3b8" font-size="9" text-anchor="middle">%s %s</text>`, x+cardW/2, y+62, html.EscapeString(p.StemElement), html.EscapeString(p.StemPolarity)))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" fill="%s" font-size="16" font-weight="700" text-anchor="middle">%s</text>`, x+cardW/2, y+88, elemColor[p.BranchElement], html.EscapeString(p.Branch)))
		b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="%.1f" y="%.1f" fill="#94a3b8" font-size="9" text-anchor="middle">%s (%s)</text>`, x+cardW/2, y+104, html.EscapeString(p.BranchAnimal), html.EscapeString(p.BranchElement)))
	}

	// Wu Xing 5-Element balance bars
	b.WriteString(`<text class="svg-label" x="22" y="192" fill="#f8fafc" font-size="13" font-weight="600">Баланс 5 стихий У-Син</text>`)
	order := []string{"Дерево", "Огонь", "Земля", "Металл", "Вода"}
	maxVal := 8.0
	for i, el := range order {
		cnt := bz.WuXing[el]
		y := 204.0 + float64(i)*17.0
		bw := (float64(cnt) / maxVal) * 260.0
		if bw < 4 && cnt > 0 {
			bw = 4
		}
		b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="22" y="%.1f" fill="#cbd5e1" font-size="11">%s</text>`, y+11, el))
		b.WriteString(fmt.Sprintf(`<rect class="svg-bar-track" x="98" y="%.1f" width="260" height="11" rx="3" fill="#1e293b"/>`, y))
		b.WriteString(fmt.Sprintf(`<rect x="98" y="%.1f" width="%.1f" height="11" rx="3" fill="%s"/>`, y, bw, elemColor[el]))
		b.WriteString(fmt.Sprintf(`<text class="svg-label" x="370" y="%.1f" fill="#e2e8f0" font-size="11">%d</text>`, y+10, cnt))
	}

	b.WriteString(`</svg>`)
	return b.String()
}

// RenderPythagorasSVG renders the 3x3 Pythagoras Psychomatrix and the 7-point Fate & Will curve.
func RenderPythagorasSVG(res domain.ChartResult) string {
	py := res.Pythagoras
	if py == nil || len(py.Cells) != 9 {
		return ""
	}
	const w = 620.0
	const h = 300.0
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" class="astro-svg pythagoras-svg">`, w, h))
	b.WriteString(`<rect class="svg-bg" width="100%" height="100%" fill="#0f172a" rx="16"/>`)
	b.WriteString(fmt.Sprintf(`<text class="svg-label" x="22" y="30" fill="#f8fafc" font-size="14" font-weight="600">Квадрат Пифагора (Число пути %d · Рабочие числа %d/%d/%d/%d)</text>`,
		py.LifePath, py.WorkingNumbers[0], py.WorkingNumbers[1], py.WorkingNumbers[2], py.WorkingNumbers[3]))

	// Left: 3x3 grid (standard layout: col 0 = 1,2,3; col 1 = 4,5,6; col 2 = 7,8,9)
	const cell = 72.0
	for idx, c := range py.Cells {
		col := idx / 3
		row := idx % 3
		x := 22.0 + float64(col)*(cell+6)
		y := 48.0 + float64(row)*(cell+6)
		b.WriteString(fmt.Sprintf(`<rect class="svg-inner-bg svg-ring" x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="8" fill="#0b1220" stroke="#334155" stroke-width="1.3"/>`, x, y, cell, cell))
		b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="%.1f" y="%.1f" fill="#94a3b8" font-size="8.5" text-anchor="middle">%s</text>`, x+cell/2, y+16, html.EscapeString(truncateRunes(c.Title, 13))))
		b.WriteString(fmt.Sprintf(`<text class="svg-label" x="%.1f" y="%.1f" fill="#38bdf8" font-size="18" font-weight="700" text-anchor="middle">%s</text>`, x+cell/2, y+46, html.EscapeString(c.Value)))
	}

	// Right: Fate & Will 7-point line chart
	const gx = 286.0
	const gy = 56.0
	const gw = 304.0
	const gh = 186.0
	b.WriteString(fmt.Sprintf(`<rect class="svg-inner-bg svg-ring" x="%.0f" y="%.0f" width="%.0f" height="%.0f" rx="10" fill="#0b1220" stroke="#334155" stroke-width="1.2"/>`, gx, gy, gw, gh))
	b.WriteString(`<text class="svg-label" x="286" y="48" fill="#f8fafc" font-size="11.5" font-weight="600">График Судьбы (голубой) и Воли (оранжевый)</text>`)

	drawCurve := func(pts []int, color string) {
		if len(pts) == 0 {
			return
		}
		var coords []string
		for i, v := range pts {
			px := gx + 20.0 + float64(i)*((gw-40.0)/6.0)
			pyCoord := gy + gh - 26.0 - (float64(v)/9.0)*(gh-48.0)
			coords = append(coords, fmt.Sprintf("%.1f,%.1f", px, pyCoord))
		}
		b.WriteString(fmt.Sprintf(`<polyline points="%s" fill="none" stroke="%s" stroke-width="2.2"/>`, strings.Join(coords, " "), color))
		for i, v := range pts {
			px := gx + 20.0 + float64(i)*((gw-40.0)/6.0)
			pyCoord := gy + gh - 26.0 - (float64(v)/9.0)*(gh-48.0)
			b.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="4" fill="%s"/>`, px, pyCoord, color))
			b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="%.1f" y="%.1f" fill="#94a3b8" font-size="8.5" text-anchor="middle">%dл</text>`, px, gy+gh-8, i*12))
		}
	}
	drawCurve(py.FateCurve, "#38bdf8")
	drawCurve(py.WillCurve, "#f59e0b")

	b.WriteString(`</svg>`)
	return b.String()
}
