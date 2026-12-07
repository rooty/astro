package algorithms

import (
	"math"
	"sort"
	"time"

	"astro-service/internal/astro"
	"astro-service/internal/domain"
	"astro-service/internal/geo"
)

func wrapLon180(deg float64) float64 {
	d := astro.NormalizeDeg(deg)
	if d > 180.0 {
		d -= 360.0
	}
	return d
}

var astrocartoColors = map[string]string{
	"sun":     "#f59e0b",
	"moon":    "#94a3b8",
	"mercury": "#06b6d4",
	"venus":   "#ec4899",
	"mars":    "#ef4444",
	"jupiter": "#22c55e",
	"saturn":  "#64748b",
	"uranus":  "#38bdf8",
	"neptune": "#818cf8",
	"pluto":   "#a855f7",
}

func astrocartoTheme(bodyID, angle string) string {
	switch bodyID {
	case "sun":
		return "Признание, лидерство и яркая самореализация"
	case "moon":
		return "Дом, уют, семья и эмоциональная гармония"
	case "mercury":
		return "Учёба, переговоры, связи и интеллектуальный рост"
	case "venus":
		return "Любовь, эстетика, дипломатия и притяжение денег"
	case "mars":
		return "Энергия, прорыв, спорт и решительные действия"
	case "jupiter":
		return "Удача, масштаб, благосостояние и покровительство"
	case "saturn":
		return "Карьерный фундамент, дисциплина и долгие проекты"
	case "uranus":
		return "Свобода, инновации, технологии и резкие перемены"
	case "neptune":
		return "Вдохновение, искусство, интуиция и духовность"
	case "pluto":
		return "Трансформация, власть и глубинное влияние"
	default:
		return angle
	}
}

// ComputeAstrocartography computes planetary MC/IC/ASC/DSC lines and ranks Cities of Power.
func ComputeAstrocartography(birthTime time.Time) *domain.AstrocartoInfo {
	jd := astro.JulianDay(birthTime.UTC())
	coords := astro.ComputeGeocentricCoords(jd, false)
	t := (jd - 2451545.0) / 36525.0
	eps := (23.439291 - 0.0130042*t) * math.Pi / 180.0
	gmst := astro.NormalizeDeg(280.46061837 + 360.98564736629*(jd-2451545.0) + 0.000387933*t*t)

	allCities := geo.AllCities()
	var lines []domain.AstrocartoLine
	var hits []domain.CityPowerHit

	for _, body := range astro.Bodies {
		c := coords[body.ID]
		lam := c.Longitude * math.Pi / 180.0
		bet := c.Latitude * math.Pi / 180.0
		declRad := c.Declination * math.Pi / 180.0

		ra := astro.NormalizeDeg(math.Atan2(math.Sin(lam)*math.Cos(eps)-math.Tan(bet)*math.Sin(eps), math.Cos(lam)) * 180.0 / math.Pi)
		lonMC := wrapLon180(ra - gmst)
		lonIC := wrapLon180(lonMC + 180.0)

		color := astrocartoColors[body.ID]
		if color == "" {
			color = "#38bdf8"
		}

		// MC and IC vertical meridian lines
		lines = append(lines,
			domain.AstrocartoLine{
				Body: body.Name, Symbol: body.Symbol, Angle: "MC", Color: color,
				Points: [][2]float64{{math.Round(lonMC*100) / 100, -60}, {math.Round(lonMC*100) / 100, 60}},
			},
			domain.AstrocartoLine{
				Body: body.Name, Symbol: body.Symbol, Angle: "IC", Color: color,
				Points: [][2]float64{{math.Round(lonIC*100) / 100, -60}, {math.Round(lonIC*100) / 100, 60}},
			},
		)

		// ASC and DSC curves across latitudes -60..+60
		var ascPts, dscPts [][2]float64
		for lat := -60.0; lat <= 60.0; lat += 6.0 {
			arg := -math.Tan(lat*math.Pi/180.0) * math.Tan(declRad)
			if arg < -0.999 || arg > 0.999 {
				continue
			}
			h0 := math.Acos(arg) * 180.0 / math.Pi
			ascLon := wrapLon180(ra - h0 - gmst)
			dscLon := wrapLon180(ra + h0 - gmst)
			ascPts = append(ascPts, [2]float64{math.Round(ascLon*100) / 100, lat})
			dscPts = append(dscPts, [2]float64{math.Round(dscLon*100) / 100, lat})
		}
		if len(ascPts) > 1 {
			lines = append(lines, domain.AstrocartoLine{Body: body.Name, Symbol: body.Symbol, Angle: "ASC", Color: color, Points: ascPts})
		}
		if len(dscPts) > 1 {
			lines = append(lines, domain.AstrocartoLine{Body: body.Name, Symbol: body.Symbol, Angle: "DSC", Color: color, Points: dscPts})
		}

		// Match cities within 3.5 degrees longitude of MC/IC/ASC/DSC at city latitude
		for _, city := range allCities {
			checkAngle := func(angle string, targetLon float64) {
				orb := math.Abs(city.Lon - targetLon)
				if orb > 180 {
					orb = 360 - orb
				}
				if orb <= 3.5 {
					hits = append(hits, domain.CityPowerHit{
						City:    city.Name,
						Country: city.Country,
						Lat:     city.Lat,
						Lon:     city.Lon,
						Body:    body.Name,
						Symbol:  body.Symbol,
						Angle:   angle,
						Orb:     math.Round(orb*100) / 100,
						Theme:   astrocartoTheme(body.ID, angle),
					})
				}
			}
			checkAngle("MC", lonMC)
			checkAngle("IC", lonIC)

			arg := -math.Tan(city.Lat*math.Pi/180.0) * math.Tan(declRad)
			if arg >= -0.999 && arg <= 0.999 {
				h0 := math.Acos(arg) * 180.0 / math.Pi
				checkAngle("ASC", wrapLon180(ra-h0-gmst))
				checkAngle("DSC", wrapLon180(ra+h0-gmst))
			}
		}
	}

	sort.Slice(hits, func(i, j int) bool {
		return hits[i].Orb < hits[j].Orb
	})
	if len(hits) > 18 {
		hits = hits[:18]
	}

	return &domain.AstrocartoInfo{
		Lines:     lines,
		TopCities: hits,
	}
}
