package algorithms

import (
	"math"
	"sort"
	"strings"
	"time"

	"astro-service/internal/astro"
	"astro-service/internal/domain"
)

func isFictitiousBody(id string) bool {
	return id == "lilith" || id == "selena" || id == "north_node"
}

func isExtraBody(id string) bool {
	return isFictitiousBody(id) || id == "chiron" || id == "ceres" || id == "pallas" || id == "juno" || id == "vesta"
}

func angleSep(a, b float64) float64 {
	d := math.Mod(math.Abs(a-b), 360.0)
	if d > 180 {
		return 360.0 - d
	}
	return d
}

func isAspect(a, b, target, orb float64) bool {
	return math.Abs(angleSep(a, b)-target) <= orb
}

func subsetOfAny(pts []int, groups [][]int) bool {
	for _, g := range groups {
		allIn := true
		for _, p := range pts {
			found := false
			for _, gp := range g {
				if gp == p {
					found = true
					break
				}
			}
			if !found {
				allIn = false
				break
			}
		}
		if allIn {
			return true
		}
	}
	return false
}

type patternVertex struct {
	Longitude float64
	Name      string
}

func foldConjunctVertices(positions []domain.PlanetPosition, conjOrb float64) []patternVertex {
	sorted := make([]domain.PlanetPosition, len(positions))
	copy(sorted, positions)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Longitude < sorted[j].Longitude
	})

	var vertices []patternVertex
	used := make([]bool, len(sorted))
	for i := 0; i < len(sorted); i++ {
		if used[i] {
			continue
		}
		used[i] = true
		names := []string{sorted[i].Name}
		seedLon := sorted[i].Longitude
		for j := i + 1; j < len(sorted); j++ {
			if !used[j] && angleSep(seedLon, sorted[j].Longitude) <= conjOrb {
				used[j] = true
				names = append(names, sorted[j].Name)
			}
		}
		vertices = append(vertices, patternVertex{
			Longitude: seedLon,
			Name:      strings.Join(names, "/"),
		})
	}
	return vertices
}

// DetectAspectPatterns finds major and rare geometric configurations among planetary positions,
// folding conjunct bodies into combined vertices to avoid duplicate overlapping patterns.
func DetectAspectPatterns(positions []domain.PlanetPosition) []domain.AspectPattern {
	if len(positions) < 3 {
		return nil
	}
	vertices := foldConjunctVertices(positions, 7.0)
	n := len(vertices)
	if n < 3 {
		return nil
	}
	const (
		orbOpp      = 8.0
		orbTrine    = 7.0
		orbSquare   = 7.0
		orbSextile  = 5.0
		orbQuinc    = 3.0
		orbQuintile = 3.5
		orbBiquint  = 4.0
	)

	var patterns []domain.AspectPattern
	var grandSextileGroups [][]int
	var grandCrossGroups [][]int
	var kiteGroups [][]int

	// 0. Grand Sextile / Star of David (6 vertices spaced 60° apart with 3 oppositions)
	if n >= 6 {
		for a := 0; a < n; a++ {
			for b := a + 1; b < n; b++ {
				for c := b + 1; c < n; c++ {
					for d := c + 1; d < n; d++ {
						for e := d + 1; e < n; e++ {
							for f := e + 1; f < n; f++ {
								ring := []int{a, b, c, d, e, f} // already sorted by Longitude
								ok := true
								for k := 0; k < 6; k++ {
									if !isAspect(vertices[ring[k]].Longitude, vertices[ring[(k+1)%6]].Longitude, 60, orbSextile) {
										ok = false
										break
									}
									if k < 3 && !isAspect(vertices[ring[k]].Longitude, vertices[ring[k+3]].Longitude, 180, orbOpp) {
										ok = false
										break
									}
								}
								if ok {
									grandSextileGroups = append(grandSextileGroups, ring)
									patterns = append(patterns, domain.AspectPattern{
										Code:        "grand_sextile",
										Name:        "Большой секстиль (Звезда Давида)",
										Points:      []string{vertices[a].Name, vertices[b].Name, vertices[c].Name, vertices[d].Name, vertices[e].Name, vertices[f].Name},
										Description: "Редчайшая симметрия из шести секстилей и двух Больших тринов — исключительная гармония и многосторонние таланты.",
									})
								}
							}
						}
					}
				}
			}
		}
	}

	// 1. Grand Cross (4 vertices: 2 oppositions + 4 squares)
	for a := 0; a < n; a++ {
		for b := a + 1; b < n; b++ {
			for c := b + 1; c < n; c++ {
				for d := c + 1; d < n; d++ {
					idx := []int{a, b, c, d}
					pairs := [3][4]int{{a, b, c, d}, {a, c, b, d}, {a, d, b, c}}
					for _, pr := range pairs {
						p1, p2, p3, p4 := vertices[pr[0]].Longitude, vertices[pr[1]].Longitude, vertices[pr[2]].Longitude, vertices[pr[3]].Longitude
						if isAspect(p1, p2, 180, orbOpp) && isAspect(p3, p4, 180, orbOpp) &&
							isAspect(p1, p3, 90, orbSquare) && isAspect(p1, p4, 90, orbSquare) &&
							isAspect(p2, p3, 90, orbSquare) && isAspect(p2, p4, 90, orbSquare) {
							grandCrossGroups = append(grandCrossGroups, idx)
							patterns = append(patterns, domain.AspectPattern{
								Code:        "grand_cross",
								Name:        "Большой крест",
								Points:      []string{vertices[a].Name, vertices[b].Name, vertices[c].Name, vertices[d].Name},
								Description: "Четыре планеты образуют две оппозиции и четыре квадрата — мощный каркас преодоления и высокой выносливости.",
							})
							break
						}
					}
				}
			}
		}
	}

	// 2. Mystic Rectangle (4 vertices: 2 oppositions + 2 trines + 2 sextiles)
	for a := 0; a < n; a++ {
		for b := a + 1; b < n; b++ {
			for c := b + 1; c < n; c++ {
				for d := c + 1; d < n; d++ {
					pairs := [3][4]int{{a, b, c, d}, {a, c, b, d}, {a, d, b, c}}
					for _, pr := range pairs {
						p1, p2, p3, p4 := vertices[pr[0]].Longitude, vertices[pr[1]].Longitude, vertices[pr[2]].Longitude, vertices[pr[3]].Longitude
						if isAspect(p1, p2, 180, orbOpp) && isAspect(p3, p4, 180, orbOpp) &&
							((isAspect(p1, p3, 120, orbTrine) && isAspect(p2, p4, 120, orbTrine) && isAspect(p1, p4, 60, orbSextile) && isAspect(p2, p3, 60, orbSextile)) ||
								(isAspect(p1, p4, 120, orbTrine) && isAspect(p2, p3, 120, orbTrine) && isAspect(p1, p3, 60, orbSextile) && isAspect(p2, p4, 60, orbSextile))) {
							patterns = append(patterns, domain.AspectPattern{
								Code:        "mystic_rectangle",
								Name:        "Мистический прямоугольник",
								Points:      []string{vertices[a].Name, vertices[b].Name, vertices[c].Name, vertices[d].Name},
								Description: "Две оппозиции сбалансированы тринами и секстилями — умение превращать внутренний конфликт в практический талант.",
							})
							break
						}
					}
				}
			}
		}
	}

	// 2b. Cradle / Trapezoid (4 vertices: 3 consecutive 60° + 2 trines 120° + 1 opposition 180°)
	for a := 0; a < n; a++ {
		for b := a + 1; b < n; b++ {
			for c := b + 1; c < n; c++ {
				for d := c + 1; d < n; d++ {
					if subsetOfAny([]int{a, b, c, d}, grandSextileGroups) {
						continue
					}
					cyc := [4][4]int{{a, b, c, d}, {b, c, d, a}, {c, d, a, b}, {d, a, b, c}}
					for _, q := range cyc {
						p0, p1, p2, p3 := vertices[q[0]].Longitude, vertices[q[1]].Longitude, vertices[q[2]].Longitude, vertices[q[3]].Longitude
						if isAspect(p0, p1, 60, orbSextile) && isAspect(p1, p2, 60, orbSextile) && isAspect(p2, p3, 60, orbSextile) &&
							isAspect(p0, p2, 120, orbTrine) && isAspect(p1, p3, 120, orbTrine) &&
							isAspect(p0, p3, 180, orbOpp) {
							patterns = append(patterns, domain.AspectPattern{
								Code:        "cradle",
								Name:        "Колыбель (Трапеция)",
								Points:      []string{vertices[q[0]].Name, vertices[q[1]].Name, vertices[q[2]].Name, vertices[q[3]].Name},
								Description: "Оппозиция, смягчённая тремя секстилями и двумя тринами — защищённость и способность конструктивно выходить из кризисов.",
							})
							break
						}
					}
				}
			}
		}
	}

	// 2c. Grand Quintile / Pentagram (5 vertices spaced 72° apart)
	if n >= 5 {
		for a := 0; a < n; a++ {
			for b := a + 1; b < n; b++ {
				for c := b + 1; c < n; c++ {
					for d := c + 1; d < n; d++ {
						for e := d + 1; e < n; e++ {
							ring := [5]int{a, b, c, d, e}
							ok := true
							for k := 0; k < 5; k++ {
								if !isAspect(vertices[ring[k]].Longitude, vertices[ring[(k+1)%5]].Longitude, 72, orbQuintile) ||
									!isAspect(vertices[ring[k]].Longitude, vertices[ring[(k+2)%5]].Longitude, 144, orbBiquint) {
									ok = false
									break
								}
							}
							if ok {
								patterns = append(patterns, domain.AspectPattern{
									Code:        "grand_quintile",
									Name:        "Большой квинтиль (Пентаграмма)",
									Points:      []string{vertices[a].Name, vertices[b].Name, vertices[c].Name, vertices[d].Name, vertices[e].Name},
									Description: "Пятиконечная звезда квинтилей (72°) и биквинтилей (144°) — редкий знак творческого мастерства и созидательной свободы.",
								})
							}
						}
					}
				}
			}
		}
	}

	// 3. Kite (Grand Trine + 4th vertex opposite one vertex and sextile the other two)
	var grandTrines [][3]int
	for a := 0; a < n; a++ {
		for b := a + 1; b < n; b++ {
			if !isAspect(vertices[a].Longitude, vertices[b].Longitude, 120, orbTrine) {
				continue
			}
			for c := b + 1; c < n; c++ {
				if isAspect(vertices[a].Longitude, vertices[c].Longitude, 120, orbTrine) &&
					isAspect(vertices[b].Longitude, vertices[c].Longitude, 120, orbTrine) {
					grandTrines = append(grandTrines, [3]int{a, b, c})
				}
			}
		}
	}

	for _, gt := range grandTrines {
		for d := 0; d < n; d++ {
			if d == gt[0] || d == gt[1] || d == gt[2] {
				continue
			}
			pd := vertices[d].Longitude
			for v := 0; v < 3; v++ {
				v0 := vertices[gt[v]].Longitude
				v1 := vertices[gt[(v+1)%3]].Longitude
				v2 := vertices[gt[(v+2)%3]].Longitude
				if isAspect(pd, v0, 180, orbOpp) && isAspect(pd, v1, 60, orbSextile) && isAspect(pd, v2, 60, orbSextile) {
					kiteGroups = append(kiteGroups, []int{gt[0], gt[1], gt[2], d})
					patterns = append(patterns, domain.AspectPattern{
						Code:        "kite",
						Name:        "Воздушный змей",
						Points:      []string{vertices[gt[0]].Name, vertices[gt[1]].Name, vertices[gt[2]].Name, vertices[d].Name},
						Description: "Большой трин получает точку фокуса через оппозицию — талант с сильным целевым импульсом к реализации.",
					})
					break
				}
			}
		}
	}

	// 4. Grand Trine (if not already part of a Kite or Grand Sextile)
	for _, gt := range grandTrines {
		pts := []int{gt[0], gt[1], gt[2]}
		if subsetOfAny(pts, kiteGroups) || subsetOfAny(pts, grandSextileGroups) {
			continue
		}
		patterns = append(patterns, domain.AspectPattern{
			Code:        "grand_trine",
			Name:        "Большой трин",
			Points:      []string{vertices[gt[0]].Name, vertices[gt[1]].Name, vertices[gt[2]].Name},
			Description: "Замкнутый треугольник тринов (120°) — естественный поток удачи, одарённости и внутренней гармонии.",
		})
	}

	// 5. T-Square (if not already part of a Grand Cross)
	for a := 0; a < n; a++ {
		for b := a + 1; b < n; b++ {
			if !isAspect(vertices[a].Longitude, vertices[b].Longitude, 180, orbOpp) {
				continue
			}
			for c := 0; c < n; c++ {
				if c == a || c == b {
					continue
				}
				if isAspect(vertices[a].Longitude, vertices[c].Longitude, 90, orbSquare) &&
					isAspect(vertices[b].Longitude, vertices[c].Longitude, 90, orbSquare) {
					if subsetOfAny([]int{a, b, c}, grandCrossGroups) {
						continue
					}
					patterns = append(patterns, domain.AspectPattern{
						Code:        "t_square",
						Name:        "Т-квадрат",
						Points:      []string{vertices[a].Name, vertices[b].Name, vertices[c].Name},
						Description: "Оппозиция, сходящаяся на вершину в квадратах — точка сильного напряжения и прорыва через действие.",
					})
				}
			}
		}
	}

	// 6. Yod / Finger of Fate (sextile + 2 quincunxes 150°)
	for a := 0; a < n; a++ {
		for b := a + 1; b < n; b++ {
			if !isAspect(vertices[a].Longitude, vertices[b].Longitude, 60, orbSextile) {
				continue
			}
			for c := 0; c < n; c++ {
				if c == a || c == b {
					continue
				}
				if isAspect(vertices[a].Longitude, vertices[c].Longitude, 150, orbQuinc) &&
					isAspect(vertices[b].Longitude, vertices[c].Longitude, 150, orbQuinc) {
					patterns = append(patterns, domain.AspectPattern{
						Code:        "yod",
						Name:        "Йод (Перст судьбы)",
						Points:      []string{vertices[a].Name, vertices[b].Name, vertices[c].Name},
						Description: "Редкая конфигурация (секстиль и два квинконса по 150°) — особое предназначение, требующее тонкой настройки.",
					})
				}
			}
		}
	}

	return patterns
}

// ComputeDeclinationAspects detects Parallels (same declination) and Contra-Parallels (opposite declination) within maxOrb.
func ComputeDeclinationAspects(positions []domain.PlanetPosition, maxOrb float64) []domain.DeclinationAspect {
	if maxOrb <= 0 {
		maxOrb = 1.0
	}
	var out []domain.DeclinationAspect
	for i := 0; i < len(positions); i++ {
		if isFictitiousBody(positions[i].ID) {
			continue
		}
		for j := i + 1; j < len(positions); j++ {
			if isFictitiousBody(positions[j].ID) {
				continue
			}
			dPar := math.Abs(positions[i].Declination - positions[j].Declination)
			dContra := math.Abs(positions[i].Declination + positions[j].Declination)
			if dPar <= maxOrb {
				out = append(out, domain.DeclinationAspect{
					BodyA: positions[i].Name,
					BodyB: positions[j].Name,
					Type:  "Параллель",
					Orb:   math.Round(dPar*100) / 100,
				})
			} else if dContra <= maxOrb {
				out = append(out, domain.DeclinationAspect{
					BodyA: positions[i].Name,
					BodyB: positions[j].Name,
					Type:  "Контрпараллель",
					Orb:   math.Round(dContra*100) / 100,
				})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Orb < out[j].Orb
	})
	return out
}

// ComputeMutualReceptions detects pairs of main planets occupying each other's domicile signs.
func ComputeMutualReceptions(positions []domain.PlanetPosition) []domain.MutualReception {
	var main []domain.PlanetPosition
	for _, p := range positions {
		if !isExtraBody(p.ID) {
			main = append(main, p)
		}
	}
	var out []domain.MutualReception
	for i := 0; i < len(main); i++ {
		for j := i + 1; j < len(main); j++ {
			a, b := main[i], main[j]
			if signRulerID[a.SignIndex] == b.ID && signRulerID[b.SignIndex] == a.ID {
				out = append(out, domain.MutualReception{
					BodyA: a.Name,
					SignA: a.SignName,
					BodyB: b.Name,
					SignB: b.SignName,
				})
			}
		}
	}
	return out
}

// FindStarConjunctions returns conjunctions between planets and BrightStars within orbDeg.
func FindStarConjunctions(jd float64, positions []domain.PlanetPosition, orbDeg float64) []domain.StarHit {
	if orbDeg <= 0 {
		orbDeg = 1.5
	}
	var hits []domain.StarHit
	for _, p := range positions {
		if isExtraBody(p.ID) {
			continue
		}
		for _, star := range astro.BrightStars {
			sLon := astro.StarLongitude(star, jd)
			orb := angleSep(p.Longitude, sLon)
			if orb <= orbDeg {
				hits = append(hits, domain.StarHit{
					StarName:   star.Name,
					StarNameRu: star.NameRu,
					Body:       p.Name,
					BodySymbol: p.Symbol,
					Orb:        math.Round(orb*100) / 100,
					Longitude:  math.Round(sLon*100) / 100,
				})
			}
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		return hits[i].Orb < hits[j].Orb
	})
	return hits
}

// ComputeHemispheres counts planets in East/West and North/South hemispheres when houses are known.
func ComputeHemispheres(positions []domain.PlanetPosition) *domain.HemisphereSummary {
	var h domain.HemisphereSummary
	counted := 0
	for _, p := range positions {
		if p.House <= 0 {
			continue
		}
		counted++
		// East: Houses 10, 11, 12, 1, 2, 3; West: 4, 5, 6, 7, 8, 9
		if p.House >= 10 || p.House <= 3 {
			h.East++
		} else {
			h.West++
		}
		// North (below horizon): Houses 1..6; South (above horizon): Houses 7..12
		if p.House <= 6 {
			h.North++
		} else {
			h.South++
		}
	}
	if counted == 0 {
		return nil
	}
	return &h
}

var bodyNameByID = map[string]string{
	"sun":     "Солнце",
	"moon":    "Луна",
	"mercury": "Меркурий",
	"venus":   "Венера",
	"mars":    "Марс",
	"jupiter": "Юпитер",
	"saturn":  "Сатурн",
	"uranus":  "Уран",
	"neptune": "Нептун",
	"pluto":   "Плутон",
}

// ComputeTraditionalInfo calculates Sect, Moon Phase, Part of Fortune, and Annual Profection.
func ComputeTraditionalInfo(positions []domain.PlanetPosition, asc float64, birthDate, eventDate time.Time, timeUnknown bool) *domain.TraditionalInfo {
	var sunLon, moonLon float64
	var sunHouse int
	foundSun, foundMoon := false, false
	for _, p := range positions {
		if p.ID == "sun" {
			sunLon = p.Longitude
			sunHouse = p.House
			foundSun = true
		} else if p.ID == "moon" {
			moonLon = p.Longitude
			foundMoon = true
		}
	}
	if !foundSun || !foundMoon {
		return nil
	}

	// Sect: Day if Sun is above horizon (Houses 7..12) or angle above DSC..ASC
	isDay := sunHouse >= 7 && sunHouse <= 12
	if sunHouse == 0 {
		// Fallback using angular distance from ASC
		diffFromAsc := astro.NormalizeDeg(sunLon - asc)
		isDay = diffFromAsc >= 180.0
	}
	sect := "Ночная"
	if isDay {
		sect = "Дневная"
	}

	// Moon phase & illumination
	phaseAngle := astro.NormalizeDeg(moonLon - sunLon)
	illum := (1.0 - math.Cos(phaseAngle*math.Pi/180.0)) / 2.0 * 100.0
	lunarDay := int(math.Floor(phaseAngle/12.0)) + 1
	if lunarDay < 1 {
		lunarDay = 1
	} else if lunarDay > 30 {
		lunarDay = 30
	}

	var phaseName string
	switch {
	case phaseAngle < 22.5 || phaseAngle >= 337.5:
		phaseName = "Новолуние"
	case phaseAngle < 67.5:
		phaseName = "Растущий серп"
	case phaseAngle < 112.5:
		phaseName = "Первая четверть"
	case phaseAngle < 157.5:
		phaseName = "Растущая Луна"
	case phaseAngle < 202.5:
		phaseName = "Полнолуние"
	case phaseAngle < 247.5:
		phaseName = "Убывающая Луна"
	case phaseAngle < 292.5:
		phaseName = "Последняя четверть"
	default:
		phaseName = "Старая Луна"
	}

	// Part of Fortune: Day = ASC + Moon - Sun; Night = ASC + Sun - Moon
	var fortuneLon float64
	if isDay {
		fortuneLon = astro.NormalizeDeg(asc + moonLon - sunLon)
	} else {
		fortuneLon = astro.NormalizeDeg(asc + sunLon - moonLon)
	}
	fSignIdx := int(fortuneLon/30.0) % 12
	fSign := astro.Signs[fSignIdx]
	fHouse := 0
	if !timeUnknown {
		ascSign := int(asc/30.0) % 12
		fHouse = ((fSignIdx - ascSign + 12) % 12) + 1
	}

	// Annual Profection for eventDate
	age := int(math.Floor(eventDate.Sub(birthDate).Hours() / (24.0 * 365.2422)))
	if age < 0 {
		age = 0
	}
	profHouse := (age % 12) + 1
	ascSign := int(asc/30.0) % 12
	profSignIdx := (ascSign + profHouse - 1) % 12
	profSign := astro.Signs[profSignIdx]
	lordID := signRulerID[profSignIdx]
	lordName := bodyNameByID[lordID]

	return &domain.TraditionalInfo{
		Sect:            sect,
		MoonPhase:       phaseName,
		MoonIllumPct:    math.Round(illum*10) / 10,
		LunarDay:        lunarDay,
		FortuneSign:     fSign.Name,
		FortuneDegree:   math.Round(math.Mod(fortuneLon, 30.0)*100) / 100,
		FortuneHouse:    fHouse,
		ProfectionAge:   age,
		ProfectionHouse: profHouse,
		ProfectionSign:  profSign.Name,
		ProfectionLord:  lordName,
	}
}

// ComputeChartShape classifies the Jones chart shape (Bundle, Bowl, Bucket, Locomotive, Seesaw, Splash, Splay).
func ComputeChartShape(positions []domain.PlanetPosition) *domain.ChartShapeInfo {
	var planets []domain.PlanetPosition
	for _, p := range positions {
		if !isExtraBody(p.ID) {
			planets = append(planets, p)
		}
	}
	n := len(planets)
	if n < 3 {
		return nil
	}

	sort.Slice(planets, func(i, j int) bool {
		return planets[i].Longitude < planets[j].Longitude
	})

	bigGap := -1.0
	leading := planets[0].Name
	largeGapCount := 0
	for i := 0; i < n; i++ {
		next := (i + 1) % n
		gap := astro.NormalizeDeg(planets[next].Longitude - planets[i].Longitude)
		if gap >= 60.0 {
			largeGapCount++
		}
		if gap > bigGap {
			bigGap = gap
			leading = planets[next].Name
		}
	}
	span := 360.0 - bigGap

	spanWithout := func(skipIdx int) (float64, bool) {
		var rest []float64
		for i, p := range planets {
			if i != skipIdx {
				rest = append(rest, p.Longitude)
			}
		}
		m := len(rest)
		maxG := 0.0
		for i := 0; i < m; i++ {
			g := astro.NormalizeDeg(rest[(i+1)%m] - rest[i])
			if g > maxG {
				maxG = g
			}
		}
		isolated := true
		for i, p := range planets {
			if i != skipIdx && angleSep(planets[skipIdx].Longitude, p.Longitude) < 60.0 {
				isolated = false
				break
			}
		}
		return 360.0 - maxG, isolated
	}

	code := "splay"
	name := "Веер (Свободная)"
	handle := ""

	if span <= 120.0 {
		code = "bundle"
		name = "Сгусток (Пучок)"
	} else if span <= 180.0 {
		code = "bowl"
		name = "Чаша"
	} else {
		for i, p := range planets {
			sp, iso := spanWithout(i)
			if sp <= 180.0 && iso {
				code = "bucket"
				name = "Ведро (Корзина)"
				handle = p.Name
				break
			}
		}
		if code == "splay" {
			if span <= 240.0 {
				code = "locomotive"
				name = "Локомотив"
			} else if largeGapCount >= 2 {
				code = "seesaw"
				name = "Качели"
			} else if bigGap < 60.0 {
				code = "splash"
				name = "Брызги"
			}
		}
	}

	return &domain.ChartShapeInfo{
		Code:    code,
		Name:    name,
		Leading: leading,
		Handle:  handle,
		Span:    math.Round(span*10) / 10,
	}
}

// ComputeDominants returns the top 3 dominant planets and top 3 weighted zodiac signs.
func ComputeDominants(positions []domain.PlanetPosition, ascDeg float64, timeUnknown bool) ([]domain.DominantPlanet, []domain.DominantSign) {
	score := make(map[string]float64, 10)
	reasons := make(map[string][]string, 10)
	meta := make(map[string]domain.PlanetPosition, 10)

	var mainPlanets []domain.PlanetPosition
	for _, p := range positions {
		if !isExtraBody(p.ID) {
			score[p.ID] = 0
			meta[p.ID] = p
			mainPlanets = append(mainPlanets, p)
		}
	}

	addReason := func(id string, pts float64, reason string) {
		if _, ok := score[id]; !ok {
			return
		}
		score[id] += pts
		for _, r := range reasons[id] {
			if r == reason {
				return
			}
		}
		reasons[id] = append(reasons[id], reason)
	}

	if !timeUnknown {
		ascSignIdx := int(ascDeg/30.0) % 12
		addReason(signRulerID[ascSignIdx], 3.0, "Управитель ASC")
	}
	if sun, ok := meta["sun"]; ok {
		addReason(signRulerID[sun.SignIndex], 2.0, "Управитель Солнца")
	}
	if moon, ok := meta["moon"]; ok {
		addReason(signRulerID[moon.SignIndex], 2.0, "Управитель Луны")
	}

	for _, p := range mainPlanets {
		if p.Dignity == "Обитель" {
			addReason(p.ID, 1.5, "Обитель")
		} else if p.Dignity == "Экзальтация" {
			addReason(p.ID, 1.0, "Экзальтация")
		}
		if p.House == 1 || p.House == 4 || p.House == 7 || p.House == 10 {
			addReason(p.ID, 2.0, "Угловой дом")
		}
		aspCount := 0
		for _, q := range mainPlanets {
			if q.ID == p.ID {
				continue
			}
			for _, spec := range majorAspects {
				if isAspect(p.Longitude, q.Longitude, spec.Angle, spec.MaxOrb) {
					aspCount++
					break
				}
			}
		}
		score[p.ID] += 0.5 * float64(aspCount)
		if aspCount >= 5 {
			addReason(p.ID, 0, "Много аспектов")
		}
	}

	ids := make([]string, 0, len(score))
	for id := range score {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		if score[ids[i]] == score[ids[j]] {
			return ids[i] < ids[j]
		}
		return score[ids[i]] > score[ids[j]]
	})
	if len(ids) > 3 {
		ids = ids[:3]
	}
	domPlanets := make([]domain.DominantPlanet, 0, len(ids))
	for _, id := range ids {
		p := meta[id]
		domPlanets = append(domPlanets, domain.DominantPlanet{
			Name:    p.Name,
			Symbol:  p.Symbol,
			Score:   math.Round(score[id]*10) / 10,
			Reasons: reasons[id],
		})
	}

	// Dominant signs
	signWeights := map[string]float64{
		"sun": 3.0, "moon": 3.0,
		"mercury": 2.0, "venus": 2.0, "mars": 2.0,
		"jupiter": 1.5, "saturn": 1.5,
		"uranus": 1.0, "neptune": 1.0, "pluto": 1.0,
	}
	signAcc := make(map[int]float64)
	totalW := 0.0
	for _, p := range mainPlanets {
		w := signWeights[p.ID]
		if w > 0 {
			signAcc[p.SignIndex] += w
			totalW += w
		}
	}
	if !timeUnknown {
		ascSignIdx := int(ascDeg/30.0) % 12
		signAcc[ascSignIdx] += 3.0
		totalW += 3.0
	}

	var sIdxs []int
	for idx := range signAcc {
		sIdxs = append(sIdxs, idx)
	}
	sort.Slice(sIdxs, func(i, j int) bool {
		if signAcc[sIdxs[i]] == signAcc[sIdxs[j]] {
			return sIdxs[i] < sIdxs[j]
		}
		return signAcc[sIdxs[i]] > signAcc[sIdxs[j]]
	})
	if len(sIdxs) > 3 {
		sIdxs = sIdxs[:3]
	}
	domSigns := make([]domain.DominantSign, 0, len(sIdxs))
	for _, idx := range sIdxs {
		s := astro.Signs[idx]
		pct := 0
		if totalW > 0 {
			pct = int(math.Round(100.0 * signAcc[idx] / totalW))
		}
		domSigns = append(domSigns, domain.DominantSign{
			Sign:    s.Name,
			Symbol:  s.Symbol,
			Percent: pct,
		})
	}

	return domPlanets, domSigns
}
