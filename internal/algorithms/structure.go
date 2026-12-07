package algorithms

import (
	"math"
	"sort"

	"astro-service/internal/astro"
	"astro-service/internal/domain"
)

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

// DetectAspectPatterns finds major geometric configurations among planetary positions.
func DetectAspectPatterns(positions []domain.PlanetPosition) []domain.AspectPattern {
	n := len(positions)
	if n < 3 {
		return nil
	}
	const (
		orbOpp     = 8.0
		orbTrine   = 7.0
		orbSquare  = 7.0
		orbSextile = 5.0
		orbQuinc   = 3.0
	)

	var patterns []domain.AspectPattern
	var grandCrossGroups [][]int
	var kiteGroups [][]int

	// 1. Grand Cross (4 planets: 2 oppositions + 4 squares)
	for a := 0; a < n; a++ {
		for b := a + 1; b < n; b++ {
			for c := b + 1; c < n; c++ {
				for d := c + 1; d < n; d++ {
					idx := []int{a, b, c, d}
					// Check if we can pair them into 2 oppositions and 4 squares
					pairs := [3][4]int{{a, b, c, d}, {a, c, b, d}, {a, d, b, c}}
					for _, pr := range pairs {
						p1, p2, p3, p4 := positions[pr[0]].Longitude, positions[pr[1]].Longitude, positions[pr[2]].Longitude, positions[pr[3]].Longitude
						if isAspect(p1, p2, 180, orbOpp) && isAspect(p3, p4, 180, orbOpp) &&
							isAspect(p1, p3, 90, orbSquare) && isAspect(p1, p4, 90, orbSquare) &&
							isAspect(p2, p3, 90, orbSquare) && isAspect(p2, p4, 90, orbSquare) {
							grandCrossGroups = append(grandCrossGroups, idx)
							patterns = append(patterns, domain.AspectPattern{
								Code:        "grand_cross",
								Name:        "Большой крест",
								Points:      []string{positions[a].Name, positions[b].Name, positions[c].Name, positions[d].Name},
								Description: "Четыре планеты образуют две оппозиции и четыре квадрата — мощный каркас преодоления и высокой выносливости.",
							})
							break
						}
					}
				}
			}
		}
	}

	// 2. Mystic Rectangle (4 planets: 2 oppositions + 2 trines + 2 sextiles)
	for a := 0; a < n; a++ {
		for b := a + 1; b < n; b++ {
			for c := b + 1; c < n; c++ {
				for d := c + 1; d < n; d++ {
					pairs := [3][4]int{{a, b, c, d}, {a, c, b, d}, {a, d, b, c}}
					for _, pr := range pairs {
						p1, p2, p3, p4 := positions[pr[0]].Longitude, positions[pr[1]].Longitude, positions[pr[2]].Longitude, positions[pr[3]].Longitude
						if isAspect(p1, p2, 180, orbOpp) && isAspect(p3, p4, 180, orbOpp) &&
							((isAspect(p1, p3, 120, orbTrine) && isAspect(p2, p4, 120, orbTrine) && isAspect(p1, p4, 60, orbSextile) && isAspect(p2, p3, 60, orbSextile)) ||
								(isAspect(p1, p4, 120, orbTrine) && isAspect(p2, p3, 120, orbTrine) && isAspect(p1, p3, 60, orbSextile) && isAspect(p2, p4, 60, orbSextile))) {
							patterns = append(patterns, domain.AspectPattern{
								Code:        "mystic_rectangle",
								Name:        "Мистический прямоугольник",
								Points:      []string{positions[a].Name, positions[b].Name, positions[c].Name, positions[d].Name},
								Description: "Две оппозиции сбалансированы тринами и секстилями — умение превращать внутренний конфликт в практический талант.",
							})
							break
						}
					}
				}
			}
		}
	}

	// 3. Kite (Grand Trine + 4th planet opposite one vertex and sextile the other two)
	var grandTrines [][3]int
	for a := 0; a < n; a++ {
		for b := a + 1; b < n; b++ {
			if !isAspect(positions[a].Longitude, positions[b].Longitude, 120, orbTrine) {
				continue
			}
			for c := b + 1; c < n; c++ {
				if isAspect(positions[a].Longitude, positions[c].Longitude, 120, orbTrine) &&
					isAspect(positions[b].Longitude, positions[c].Longitude, 120, orbTrine) {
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
			pd := positions[d].Longitude
			for v := 0; v < 3; v++ {
				v0 := positions[gt[v]].Longitude
				v1 := positions[gt[(v+1)%3]].Longitude
				v2 := positions[gt[(v+2)%3]].Longitude
				if isAspect(pd, v0, 180, orbOpp) && isAspect(pd, v1, 60, orbSextile) && isAspect(pd, v2, 60, orbSextile) {
					kiteGroups = append(kiteGroups, []int{gt[0], gt[1], gt[2], d})
					patterns = append(patterns, domain.AspectPattern{
						Code:        "kite",
						Name:        "Воздушный змей",
						Points:      []string{positions[gt[0]].Name, positions[gt[1]].Name, positions[gt[2]].Name, positions[d].Name},
						Description: "Большой трин получает точку фокуса через оппозицию — талант с сильным целевым импульсом к реализации.",
					})
					break
				}
			}
		}
	}

	// 4. Grand Trine (if not already part of a Kite)
	for _, gt := range grandTrines {
		if subsetOfAny([]int{gt[0], gt[1], gt[2]}, kiteGroups) {
			continue
		}
		patterns = append(patterns, domain.AspectPattern{
			Code:        "grand_trine",
			Name:        "Большой трин",
			Points:      []string{positions[gt[0]].Name, positions[gt[1]].Name, positions[gt[2]].Name},
			Description: "Замкнутый треугольник тринов (120°) — естественный поток удачи, одарённости и внутренней гармонии.",
		})
	}

	// 5. T-Square (if not already part of a Grand Cross)
	for a := 0; a < n; a++ {
		for b := a + 1; b < n; b++ {
			if !isAspect(positions[a].Longitude, positions[b].Longitude, 180, orbOpp) {
				continue
			}
			for c := 0; c < n; c++ {
				if c == a || c == b {
					continue
				}
				if isAspect(positions[a].Longitude, positions[c].Longitude, 90, orbSquare) &&
					isAspect(positions[b].Longitude, positions[c].Longitude, 90, orbSquare) {
					if subsetOfAny([]int{a, b, c}, grandCrossGroups) {
						continue
					}
					patterns = append(patterns, domain.AspectPattern{
						Code:        "t_square",
						Name:        "Т-квадрат",
						Points:      []string{positions[a].Name, positions[b].Name, positions[c].Name},
						Description: "Оппозиция, сходящаяся на вершину в квадратах — точка сильного напряжения и прорыва через действие.",
					})
				}
			}
		}
	}

	// 6. Yod / Finger of Fate (sextile + 2 quincunxes 150°)
	for a := 0; a < n; a++ {
		for b := a + 1; b < n; b++ {
			if !isAspect(positions[a].Longitude, positions[b].Longitude, 60, orbSextile) {
				continue
			}
			for c := 0; c < n; c++ {
				if c == a || c == b {
					continue
				}
				if isAspect(positions[a].Longitude, positions[c].Longitude, 150, orbQuinc) &&
					isAspect(positions[b].Longitude, positions[c].Longitude, 150, orbQuinc) {
					patterns = append(patterns, domain.AspectPattern{
						Code:        "yod",
						Name:        "Йод (Перст судьбы)",
						Points:      []string{positions[a].Name, positions[b].Name, positions[c].Name},
						Description: "Редкая конфигурация (секстиль и два квинконса по 150°) — особое предназначение, требующее тонкой настройки.",
					})
				}
			}
		}
	}

	return patterns
}

// FindStarConjunctions returns conjunctions between planets and BrightStars within orbDeg.
func FindStarConjunctions(jd float64, positions []domain.PlanetPosition, orbDeg float64) []domain.StarHit {
	if orbDeg <= 0 {
		orbDeg = 1.5
	}
	var hits []domain.StarHit
	for _, p := range positions {
		if p.ID == "lilith" || p.ID == "selena" || p.ID == "north_node" {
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
