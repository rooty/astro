package render

import (
	"fmt"
	"html"
	"math"
	"strings"

	"astro-service/internal/astro"
	"astro-service/internal/domain"
)

const deg2rad = math.Pi / 180.0

func polar(cx, cy, r, angleDeg float64) (float64, float64) {
	// Place 0 deg (Aries) on the left (180 deg SVG) and go counter-clockwise,
	// or standard astrological orientation relative to Ascendant.
	rad := (180.0 - angleDeg) * deg2rad
	return cx + r*math.Cos(rad), cy + r*math.Sin(rad)
}

// RenderNatalWheelSVG renders the natal birth chart wheel when NatalPositions are present.
func RenderNatalWheelSVG(res domain.ChartResult) string {
	if len(res.NatalPositions) == 0 {
		return ""
	}
	natalChart := domain.ChartResult{
		Input:       res.Input,
		AlgorithmID: "natal",
		Positions:   res.NatalPositions,
		Aspects:     res.NatalAspects,
	}
	return RenderWheelSVG(natalChart)
}

// RenderWheelSVG renders an astrological natal/harmonic wheel as a self-contained SVG.
func RenderWheelSVG(res domain.ChartResult) string {
	const size = 560.0
	const cx, cy = 280.0, 280.0
	const outerR = 250.0
	const signInnerR = 205.0
	const planetR = 175.0
	const innerR = 135.0

	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" class="astro-svg wheel-svg">`, size, size))
	b.WriteString(`<rect class="svg-bg" width="100%" height="100%" fill="#0f172a" rx="16"/>`)

	// Zodiac sectors
	elemColors := map[domain.Element]string{
		domain.ElementFire:  "#7f1d1d",
		domain.ElementEarth: "#14532d",
		domain.ElementAir:   "#1e3a8a",
		domain.ElementWater: "#312e81",
	}

	for i := 0; i < 12; i++ {
		startDeg := float64(i * 30)
		endDeg := startDeg + 30.0
		x1, y1 := polar(cx, cy, outerR, startDeg)
		x2, y2 := polar(cx, cy, outerR, endDeg)
		x3, y3 := polar(cx, cy, signInnerR, endDeg)
		x4, y4 := polar(cx, cy, signInnerR, startDeg)

		sign := astro.Signs[i]
		fill := elemColors[sign.Element]
		b.WriteString(fmt.Sprintf(
			`<path class="svg-sector" d="M %.2f %.2f A %.0f %.0f 0 0 0 %.2f %.2f L %.2f %.2f A %.0f %.0f 0 0 1 %.2f %.2f Z" fill="%s" fill-opacity="0.45" stroke="#334155" stroke-width="1"/>`,
			x1, y1, outerR, outerR, x2, y2, x3, y3, signInnerR, signInnerR, x4, y4, fill,
		))

		midDeg := startDeg + 15.0
		sx, sy := polar(cx, cy, (outerR+signInnerR)/2.0, midDeg)
		b.WriteString(fmt.Sprintf(
			`<text class="svg-sign" x="%.2f" y="%.2f" fill="#ffffff" font-size="20" font-weight="600" font-family="'Apple Symbols', 'Segoe UI Symbol', 'Noto Sans Symbols', sans-serif" text-anchor="middle" dominant-baseline="central">%s</text>`,
			sx, sy, html.EscapeString(sign.Symbol),
		))
	}

	// Inner circle & house/aspect ring
	b.WriteString(fmt.Sprintf(`<circle class="svg-inner-bg svg-ring" cx="%.0f" cy="%.0f" r="%.0f" fill="#0b1220" stroke="#475569" stroke-width="1.6"/>`, cx, cy, signInnerR))
	b.WriteString(fmt.Sprintf(`<circle class="svg-ring" cx="%.0f" cy="%.0f" r="%.0f" fill="none" stroke="#334155" stroke-width="1.5"/>`, cx, cy, innerR))

	// House cusps and ASC/IC/DSC/MC axes (when available)
	if len(res.HouseCusps) == 12 {
		angleLabels := map[int]string{0: "ASC", 3: "IC", 6: "DSC", 9: "MC"}
		for i, cusp := range res.HouseCusps {
			hx1, hy1 := polar(cx, cy, signInnerR, cusp)
			hx2, hy2 := polar(cx, cy, innerR, cusp)
			if lbl, isAngle := angleLabels[i]; isAngle {
				b.WriteString(fmt.Sprintf(`<line class="svg-tick" x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#94a3b8" stroke-width="1.8" stroke-opacity="0.85"/>`, hx1, hy1, hx2, hy2))
				lx, ly := polar(cx, cy, innerR+12, cusp+4)
				b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="%.2f" y="%.2f" fill="#94a3b8" font-size="9" font-weight="700" text-anchor="middle" dominant-baseline="central">%s</text>`, lx, ly, lbl))
			} else {
				b.WriteString(fmt.Sprintf(`<line class="svg-ring" x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#334155" stroke-width="0.9" stroke-dasharray="3 3" stroke-opacity="0.7"/>`, hx1, hy1, hx2, hy2))
			}
			// House number in the middle of the house span
			nextCusp := res.HouseCusps[(i+1)%12]
			span := astro.NormalizeDeg(nextCusp - cusp)
			midHouse := astro.NormalizeDeg(cusp + span/2.0)
			nx, ny := polar(cx, cy, innerR+11, midHouse)
			b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="%.2f" y="%.2f" fill="#64748b" font-size="9" text-anchor="middle" dominant-baseline="central">%d</text>`, nx, ny, i+1))
		}
	}

	// Lookup map for planet coordinates
	posMap := make(map[string]domain.PlanetPosition, len(res.Positions))
	for _, p := range res.Positions {
		posMap[p.Name] = p
	}

	// Aspect lines inside innerR
	for _, asp := range res.Aspects {
		pa, okA := posMap[asp.BodyA]
		pb, okB := posMap[asp.BodyB]
		if !okA || !okB {
			continue
		}
		x1, y1 := polar(cx, cy, innerR, pa.Longitude)
		x2, y2 := polar(cx, cy, innerR, pb.Longitude)
		color := "#38bdf8"
		dash := ""
		switch asp.Group {
		case "Творческий":
			color = "#34d399"
			dash = ` stroke-dasharray="4 3"`
		case "Кармический":
			color = "#c084fc"
			dash = ` stroke-dasharray="6 3"`
		default:
			if !asp.Harmonic {
				color = "#fb7185"
				if asp.Angle == 90 {
					dash = ` stroke-dasharray="7 3"`
				}
			}
		}
		opacity := 0.65 + 0.35*(asp.Exactness/100.0)
		width := 2.2
		if asp.Exactness >= 70 {
			width = 2.9
		}
		b.WriteString(fmt.Sprintf(
			`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="%s" stroke-width="%.1f" stroke-opacity="%.2f" stroke-linecap="round"%s><title>%s %s %s (орбис %.2f°)</title></line>`,
			x1, y1, x2, y2, color, width, opacity, dash,
			html.EscapeString(asp.BodyA), html.EscapeString(asp.Symbol), html.EscapeString(asp.BodyB), asp.Orb,
		))
	}

	// Planets with multi-tier angular collision stagger
	placedLons := make([]float64, 0, len(res.Positions))
	placedRadii := make([]float64, 0, len(res.Positions))
	for _, p := range res.Positions {
		rOffset := planetR
		for tier := 0; tier < 3; tier++ {
			conflict := false
			for k, prevLon := range placedLons {
				if math.Abs(placedRadii[k]-rOffset) > 10 {
					continue
				}
				diff := math.Abs(p.Longitude - prevLon)
				if diff > 180 {
					diff = 360 - diff
				}
				if diff < 16 {
					conflict = true
					break
				}
			}
			if !conflict {
				break
			}
			rOffset -= 26
		}
		placedLons = append(placedLons, p.Longitude)
		placedRadii = append(placedRadii, rOffset)

		// Tick on innerR
		tx1, ty1 := polar(cx, cy, signInnerR, p.Longitude)
		tx2, ty2 := polar(cx, cy, signInnerR-10, p.Longitude)
		b.WriteString(fmt.Sprintf(`<line class="svg-tick" x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#cbd5e1" stroke-width="1.4"/>`, tx1, ty1, tx2, ty2))

		px, py := polar(cx, cy, rOffset, p.Longitude)
		b.WriteString(fmt.Sprintf(
			`<circle class="svg-planet-bg" cx="%.2f" cy="%.2f" r="17" fill="#0f172a" stroke="#38bdf8" stroke-width="2"/>`,
			px, py,
		))
		retroSuffix := ""
		if p.Retrograde {
			retroSuffix = " ℞"
		}
		b.WriteString(fmt.Sprintf(
			`<text class="svg-planet-text" x="%.2f" y="%.2f" fill="#ffffff" font-size="18" font-weight="700" font-family="'Apple Symbols', 'Segoe UI Symbol', 'Noto Sans Symbols', sans-serif" text-anchor="middle" dominant-baseline="central"><title>%s%s: %.1f° %s</title>%s</text>`,
			px, py, html.EscapeString(p.Name), retroSuffix, p.DegreeInSign, html.EscapeString(p.SignName), html.EscapeString(p.Symbol),
		))
		if p.Retrograde {
			b.WriteString(fmt.Sprintf(`<text x="%.2f" y="%.2f" fill="#fb7185" font-size="9" font-weight="700" text-anchor="middle">℞</text>`, px+15, py-11))
		}
	}

	// Center label with subtle backdrop so aspect lines stay crisp around it
	b.WriteString(fmt.Sprintf(`<circle class="svg-inner-bg svg-ring" cx="%.0f" cy="%.0f" r="42" fill="#0b1220" fill-opacity="0.72" stroke="#1e293b" stroke-width="1"/>`, cx, cy))
	centerDate := res.Input.Date
	if res.AlgorithmID == "synastry" && res.Input.PartnerDate != nil && !res.Input.PartnerDate.IsZero() {
		centerDate = *res.Input.PartnerDate
	} else if res.AlgorithmID != "natal" && res.Input.EventDate != nil && !res.Input.EventDate.IsZero() {
		centerDate = *res.Input.EventDate
	}
	dateStr := centerDate.Format("2006-01-02")
	b.WriteString(fmt.Sprintf(
		`<text class="svg-muted" x="%.0f" y="%.0f" fill="#94a3b8" font-size="11" text-anchor="middle">%s</text>`,
		cx, cy-6, html.EscapeString(dateStr),
	))
	b.WriteString(fmt.Sprintf(
		`<text class="svg-label" x="%.0f" y="%.0f" fill="#e2e8f0" font-size="11" font-weight="600" text-anchor="middle">%s</text>`,
		cx, cy+10, html.EscapeString(res.AlgorithmID),
	))

	b.WriteString(`</svg>`)
	return b.String()
}

// RenderBalanceSVG renders an SVG bar chart of Elements and Modalities.
func RenderBalanceSVG(res domain.ChartResult) string {
	const width = 560.0
	const height = 340.0
	const barMaxW = 280.0
	const startX = 155.0

	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" class="astro-svg balance-svg">`, width, height))
	b.WriteString(`<rect class="svg-bg" width="100%" height="100%" fill="#0f172a" rx="16"/>`)

	b.WriteString(`<text class="svg-label" x="24" y="34" fill="#f8fafc" font-size="15" font-weight="600">Баланс стихий</text>`)
	elemColors := map[string]string{
		"Огонь":  "#ef4444",
		"Земля":  "#22c55e",
		"Воздух": "#38bdf8",
		"Вода":   "#818cf8",
	}

	y := 54.0
	for _, entry := range res.Elements {
		w := (entry.Percent / 100.0) * barMaxW
		if w < 4 && entry.Count > 0 {
			w = 4
		}
		color := elemColors[entry.Label]
		if color == "" {
			color = "#60a5fa"
		}
		b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="24" y="%.0f" fill="#cbd5e1" font-size="13">%s</text>`, y+15, html.EscapeString(entry.Label)))
		b.WriteString(fmt.Sprintf(`<rect class="svg-bar-track" x="%.0f" y="%.0f" width="%.0f" height="18" rx="4" fill="#1e293b"/>`, startX, y, barMaxW))
		b.WriteString(fmt.Sprintf(`<rect x="%.0f" y="%.0f" width="%.1f" height="18" rx="4" fill="%s"/>`, startX, y, w, color))
		b.WriteString(fmt.Sprintf(`<text class="svg-label" x="%.0f" y="%.0f" fill="#e2e8f0" font-size="12">%d (%.1f%%)</text>`, startX+barMaxW+14, y+14, entry.Count, entry.Percent))
		y += 30
	}

	y += 22
	b.WriteString(fmt.Sprintf(`<text class="svg-label" x="24" y="%.0f" fill="#f8fafc" font-size="15" font-weight="600">Баланс модальностей</text>`, y))
	y += 18
	modColors := map[string]string{
		"Кардинальный":  "#f59e0b",
		"Фиксированный": "#10b981",
		"Мутабельный":   "#a855f7",
	}

	for _, entry := range res.Modalities {
		w := (entry.Percent / 100.0) * barMaxW
		if w < 4 && entry.Count > 0 {
			w = 4
		}
		color := modColors[entry.Label]
		if color == "" {
			color = "#60a5fa"
		}
		b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="24" y="%.0f" fill="#cbd5e1" font-size="13">%s</text>`, y+15, html.EscapeString(entry.Label)))
		b.WriteString(fmt.Sprintf(`<rect class="svg-bar-track" x="%.0f" y="%.0f" width="%.0f" height="18" rx="4" fill="#1e293b"/>`, startX, y, barMaxW))
		b.WriteString(fmt.Sprintf(`<rect x="%.0f" y="%.0f" width="%.1f" height="18" rx="4" fill="%s"/>`, startX, y, w, color))
		b.WriteString(fmt.Sprintf(`<text class="svg-label" x="%.0f" y="%.0f" fill="#e2e8f0" font-size="12">%d (%.1f%%)</text>`, startX+barMaxW+14, y+14, entry.Count, entry.Percent))
		y += 30
	}

	b.WriteString(`</svg>`)
	return b.String()
}
