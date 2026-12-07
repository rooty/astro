package astro

import (
	"math"
	"time"

	"astro-service/internal/domain"
)

const deg2rad = math.Pi / 180.0
const rad2deg = 180.0 / math.Pi

// SignMeta holds metadata for a zodiac sign.
type SignMeta struct {
	Name     string
	Symbol   string
	Element  domain.Element
	Modality domain.Modality
}

// Signs lists all 12 zodiac signs starting from Aries (0 deg).
var Signs = [12]SignMeta{
	{Name: "Овен", Symbol: "♈", Element: domain.ElementFire, Modality: domain.ModalityCardinal},
	{Name: "Телец", Symbol: "♉", Element: domain.ElementEarth, Modality: domain.ModalityFixed},
	{Name: "Близнецы", Symbol: "♊", Element: domain.ElementAir, Modality: domain.ModalityMutable},
	{Name: "Рак", Symbol: "♋", Element: domain.ElementWater, Modality: domain.ModalityCardinal},
	{Name: "Лев", Symbol: "♌", Element: domain.ElementFire, Modality: domain.ModalityFixed},
	{Name: "Дева", Symbol: "♍", Element: domain.ElementEarth, Modality: domain.ModalityMutable},
	{Name: "Весы", Symbol: "♎", Element: domain.ElementAir, Modality: domain.ModalityCardinal},
	{Name: "Скорпион", Symbol: "♏", Element: domain.ElementWater, Modality: domain.ModalityFixed},
	{Name: "Стрелец", Symbol: "♐", Element: domain.ElementFire, Modality: domain.ModalityMutable},
	{Name: "Козерог", Symbol: "♑", Element: domain.ElementEarth, Modality: domain.ModalityCardinal},
	{Name: "Водолей", Symbol: "♒", Element: domain.ElementAir, Modality: domain.ModalityFixed},
	{Name: "Рыбы", Symbol: "♓", Element: domain.ElementWater, Modality: domain.ModalityMutable},
}

// BodySpec defines a celestial body's name and symbol.
type BodySpec struct {
	ID     string
	Name   string
	Symbol string
}

// Bodies lists the 10 classical/modern astrological bodies.
var Bodies = []BodySpec{
	{ID: "sun", Name: "Солнце", Symbol: "☉"},
	{ID: "moon", Name: "Луна", Symbol: "☽"},
	{ID: "mercury", Name: "Меркурий", Symbol: "☿"},
	{ID: "venus", Name: "Венера", Symbol: "♀"},
	{ID: "mars", Name: "Марс", Symbol: "♂"},
	{ID: "jupiter", Name: "Юпитер", Symbol: "♃"},
	{ID: "saturn", Name: "Сатурн", Symbol: "♄"},
	{ID: "uranus", Name: "Уран", Symbol: "♅"},
	{ID: "neptune", Name: "Нептун", Symbol: "♆"},
	{ID: "pluto", Name: "Плутон", Symbol: "♇"},
}

// AsteroidBodies lists Chiron and the four major asteroids (J2000.0).
var AsteroidBodies = []BodySpec{
	{ID: "chiron", Name: "Хирон", Symbol: "⚷"},
	{ID: "ceres", Name: "Церера", Symbol: "⚳"},
	{ID: "pallas", Name: "Паллада", Symbol: "⚴"},
	{ID: "juno", Name: "Юнона", Symbol: "⚵"},
	{ID: "vesta", Name: "Веста", Symbol: "⚶"},
}

// NormalizeDeg normalizes an angle in degrees to [0, 360).
func NormalizeDeg(deg float64) float64 {
	res := math.Mod(deg, 360.0)
	if res < 0 {
		res += 360.0
	}
	return res
}

// JulianDay computes the Julian Day (UT) for a given time.Time.
func JulianDay(t time.Time) float64 {
	utc := t.UTC()
	year := utc.Year()
	month := int(utc.Month())
	day := float64(utc.Day()) +
		(float64(utc.Hour())+float64(utc.Minute())/60.0+float64(utc.Second())/3600.0)/24.0

	if month <= 2 {
		year--
		month += 12
	}
	a := year / 100
	b := 2 - a + a/4

	return math.Floor(365.25*float64(year+4716)) +
		math.Floor(30.6001*float64(month+1)) +
		day + float64(b) - 1524.5
}

// LahiriAyanamsha returns the approximate Lahiri ayanamsha in degrees for a Julian Day.
func LahiriAyanamsha(jd float64) float64 {
	// J2000.0 Lahiri ayanamsha ~23.853 deg, precession ~50.29"/year
	yearsFromJ2000 := (jd - 2451545.0) / 365.25
	return 23.853 + yearsFromJ2000*(50.29/3600.0)
}

// RamanAyanamsha returns the approximate B.V. Raman ayanamsha in degrees.
func RamanAyanamsha(jd float64) float64 {
	yearsFromJ2000 := (jd - 2451545.0) / 365.25
	return 22.410 + yearsFromJ2000*(50.29/3600.0)
}

// FaganBradleyAyanamsha returns the approximate Fagan-Bradley ayanamsha in degrees.
func FaganBradleyAyanamsha(jd float64) float64 {
	yearsFromJ2000 := (jd - 2451545.0) / 365.25
	return 24.736 + yearsFromJ2000*(50.29/3600.0)
}

// MeanNorthNode returns the approximate tropical longitude of the Mean Lunar North Node.
func MeanNorthNode(jd float64) float64 {
	d := jd - 2451543.5
	return NormalizeDeg(125.1228 - 0.0529538083*d)
}

// MeanLilith returns the approximate tropical longitude of Black Moon Lilith (mean lunar apogee).
func MeanLilith(jd float64) float64 {
	d := jd - 2451543.5
	return NormalizeDeg(83.3532 + 0.11140408*d)
}

// Selena returns the approximate tropical longitude of White Moon Selena (7-year Avestan cycle).
func Selena(jd float64) float64 {
	d := jd - 2451545.0 // days from J2000.0
	// 7 tropical years = 2556.69 days; Avestan epoch ~130 deg at J2000.0
	return NormalizeDeg(130.0 + (360.0/2556.69)*d)
}

// MC computes the Medium Coeli (Midheaven) in degrees for a Julian Day and geographic longitude.
func MC(jd, lonDeg float64) float64 {
	t := (jd - 2451545.0) / 36525.0
	gmst := 280.46061837 + 360.98564736629*(jd-2451545.0) + 0.000387933*t*t - (t*t*t)/38710000.0
	lst := NormalizeDeg(gmst + lonDeg)
	eps := (23.439291 - 0.0130042*t) * deg2rad
	ramc := lst * deg2rad
	mc := math.Atan2(math.Sin(ramc), math.Cos(ramc)*math.Cos(eps)) * rad2deg
	return NormalizeDeg(mc)
}

// PorphyryCusps returns the 12 house cusps (index 0 = House 1 / ASC) using Porphyry quadrant trisection.
func PorphyryCusps(asc, mc float64) [12]float64 {
	var cusps [12]float64
	ic := NormalizeDeg(mc + 180.0)
	dsc := NormalizeDeg(asc + 180.0)

	// Quadrant 1: ASC -> IC
	q1 := NormalizeDeg(ic - asc)
	cusps[0] = asc
	cusps[1] = NormalizeDeg(asc + q1/3.0)
	cusps[2] = NormalizeDeg(asc + 2.0*q1/3.0)
	cusps[3] = ic

	// Quadrant 2: IC -> DSC
	q2 := NormalizeDeg(dsc - ic)
	cusps[4] = NormalizeDeg(ic + q2/3.0)
	cusps[5] = NormalizeDeg(ic + 2.0*q2/3.0)
	cusps[6] = dsc

	// Opposite cusps
	for i := 0; i < 6; i++ {
		cusps[i+6] = NormalizeDeg(cusps[i] + 180.0)
	}
	return cusps
}

// PlacidusCusps returns the 12 house cusps (index 0 = House 1 / ASC) using Placidus semi-arc trisection.
// Falls back to Porphyry above polar circle (|lat| >= 66 deg).
func PlacidusCusps(jd, latDeg, lonDeg float64) [12]float64 {
	asc := Ascendant(jd, latDeg, lonDeg)
	mc := MC(jd, lonDeg)
	if math.Abs(latDeg) >= 66.0 {
		return PorphyryCusps(asc, mc)
	}

	t := (jd - 2451545.0) / 36525.0
	gmst := 280.46061837 + 360.98564736629*(jd-2451545.0) + 0.000387933*t*t - (t*t*t)/38710000.0
	ramc := NormalizeDeg(gmst+lonDeg) * deg2rad
	eps := (23.439291 - 0.0130042*t) * deg2rad
	lat := latDeg * deg2rad

	placidusCusp := func(f float64, nocturnal bool) float64 {
		// Iterative semi-arc solver
		ra := ramc + f*math.Pi/2.0
		if nocturnal {
			ra = ramc + math.Pi - f*math.Pi/2.0
		}
		for iter := 0; iter < 10; iter++ {
			sinDecl := math.Sin(eps) * math.Sin(ra)
			tanDecl := sinDecl / math.Sqrt(math.Max(1e-9, 1.0-sinDecl*sinDecl))
			ad := math.Asin(math.Max(-0.999, math.Min(0.999, math.Tan(lat)*tanDecl)))
			if nocturnal {
				ra = ramc + math.Pi - f*(math.Pi/2.0+ad)
			} else {
				ra = ramc + f*(math.Pi/2.0-ad)
			}
		}
		lon := math.Atan2(math.Sin(ra), math.Cos(ra)*math.Cos(eps)) * rad2deg
		return NormalizeDeg(lon)
	}

	var cusps [12]float64
	cusps[0] = asc
	cusps[9] = mc
	cusps[10] = placidusCusp(1.0/3.0, false)
	cusps[11] = placidusCusp(2.0/3.0, false)
	cusps[1] = placidusCusp(2.0/3.0, true)
	cusps[2] = placidusCusp(1.0/3.0, true)
	cusps[3] = NormalizeDeg(mc + 180.0)
	cusps[4] = NormalizeDeg(cusps[10] + 180.0)
	cusps[5] = NormalizeDeg(cusps[11] + 180.0)
	cusps[6] = NormalizeDeg(asc + 180.0)
	cusps[7] = NormalizeDeg(cusps[1] + 180.0)
	cusps[8] = NormalizeDeg(cusps[2] + 180.0)
	return cusps
}

// KochCusps returns the 12 house cusps (index 0 = House 1 / ASC) using the Koch birthplace system.
// Falls back to Porphyry above polar circle (|lat| >= 66 deg).
func KochCusps(jd, latDeg, lonDeg float64) [12]float64 {
	asc := Ascendant(jd, latDeg, lonDeg)
	mc := MC(jd, lonDeg)
	if math.Abs(latDeg) >= 66.0 {
		return PorphyryCusps(asc, mc)
	}

	t := (jd - 2451545.0) / 36525.0
	gmst := 280.46061837 + 360.98564736629*(jd-2451545.0) + 0.000387933*t*t - (t*t*t)/38710000.0
	ramcDeg := NormalizeDeg(gmst + lonDeg)
	eps := (23.439291 - 0.0130042*t) * deg2rad
	lat := latDeg * deg2rad

	// Declination of MC and its ascensional difference
	sinDeclMC := math.Sin(eps) * math.Sin(mc*deg2rad)
	tanDeclMC := sinDeclMC / math.Sqrt(math.Max(1e-9, 1.0-sinDeclMC*sinDeclMC))
	adMC := math.Asin(math.Max(-0.999, math.Min(0.999, math.Tan(lat)*tanDeclMC))) * rad2deg

	// Helper: ecliptic point rising for a given RAMC angle
	risingAtRAMC := func(rDeg float64) float64 {
		r := NormalizeDeg(rDeg) * deg2rad
		y := math.Cos(r)
		x := -(math.Sin(eps)*math.Tan(lat) + math.Cos(eps)*math.Sin(r))
		return NormalizeDeg(math.Atan2(y, x) * rad2deg)
	}

	var cusps [12]float64
	cusps[0] = asc
	cusps[9] = mc
	cusps[10] = risingAtRAMC(ramcDeg - 60.0 - 2.0*adMC/3.0)
	cusps[11] = risingAtRAMC(ramcDeg - 30.0 - adMC/3.0)
	cusps[1] = risingAtRAMC(ramcDeg + 30.0 + adMC/3.0)
	cusps[2] = risingAtRAMC(ramcDeg + 60.0 + 2.0*adMC/3.0)
	cusps[3] = NormalizeDeg(mc + 180.0)
	cusps[4] = NormalizeDeg(cusps[10] + 180.0)
	cusps[5] = NormalizeDeg(cusps[11] + 180.0)
	cusps[6] = NormalizeDeg(asc + 180.0)
	cusps[7] = NormalizeDeg(cusps[1] + 180.0)
	cusps[8] = NormalizeDeg(cusps[2] + 180.0)
	return cusps
}

// HouseForCusps returns the 1-based house number (1..12) for a longitude given 12 cusps.
func HouseForCusps(lon float64, cusps [12]float64) int {
	lon = NormalizeDeg(lon)
	for i := 0; i < 12; i++ {
		start := cusps[i]
		end := cusps[(i+1)%12]
		span := NormalizeDeg(end - start)
		offset := NormalizeDeg(lon - start)
		if offset < span {
			return i + 1
		}
	}
	return 1
}

// Ascendant computes the approximate tropical Ascendant in degrees.
func Ascendant(jd, latDeg, lonDeg float64) float64 {
	t := (jd - 2451545.0) / 36525.0
	gmst := 280.46061837 + 360.98564736629*(jd-2451545.0) + 0.000387933*t*t - (t*t*t)/38710000.0
	lst := NormalizeDeg(gmst + lonDeg)
	eps := (23.439291 - 0.0130042*t) * deg2rad

	ramc := lst * deg2rad
	lat := latDeg * deg2rad

	y := math.Cos(ramc)
	x := -(math.Sin(eps)*math.Tan(lat) + math.Cos(eps)*math.Sin(ramc))
	asc := math.Atan2(y, x) * rad2deg
	return NormalizeDeg(asc)
}

type orbitalElements struct {
	N0, Nd float64 // Longitude of ascending node
	I0, Id float64 // Inclination
	W0, Wd float64 // Argument of perihelion
	A      float64 // Semi-major axis (AU)
	E0, Ed float64 // Eccentricity
	M0, Md float64 // Mean anomaly
}

var planetElements = map[string]orbitalElements{
	"mercury": {N0: 48.3313, Nd: 3.24587e-5, I0: 7.0047, Id: 5.00e-8, W0: 29.1241, Wd: 1.01444e-5, A: 0.387098, E0: 0.205635, Ed: 5.59e-10, M0: 168.6562, Md: 4.0923344368},
	"venus":   {N0: 76.6799, Nd: 2.46590e-5, I0: 3.3946, Id: 2.75e-8, W0: 54.8910, Wd: 1.38374e-5, A: 0.723330, E0: 0.006773, Ed: -1.302e-9, M0: 48.0052, Md: 1.6021302244},
	"mars":    {N0: 49.5574, Nd: 2.11081e-5, I0: 1.8497, Id: -1.78e-8, W0: 286.5016, Wd: 2.92961e-5, A: 1.523688, E0: 0.093405, Ed: 2.516e-9, M0: 18.6021, Md: 0.5240207766},
	"jupiter": {N0: 100.4542, Nd: 2.76854e-5, I0: 1.3030, Id: -1.557e-7, W0: 273.8777, Wd: 1.64505e-5, A: 5.20256, E0: 0.048498, Ed: 4.469e-9, M0: 19.8950, Md: 0.0830853001},
	"saturn":  {N0: 113.6634, Nd: 2.38980e-5, I0: 2.4886, Id: -1.081e-7, W0: 339.3939, Wd: 2.97661e-5, A: 9.55475, E0: 0.055546, Ed: -9.499e-9, M0: 316.9670, Md: 0.0334442282},
	"uranus":  {N0: 74.0005, Nd: 1.3978e-5, I0: 0.7733, Id: 1.9e-8, W0: 96.6612, Wd: 3.0565e-5, A: 19.18171, E0: 0.047318, Ed: 7.45e-9, M0: 142.5905, Md: 0.011725806},
	"neptune": {N0: 131.7806, Nd: 3.0173e-5, I0: 1.7700, Id: -2.55e-7, W0: 272.8461, Wd: -6.027e-6, A: 30.05826, E0: 0.008606, Ed: 2.15e-9, M0: 260.2471, Md: 0.005995147},
}

// asteroidElements uses J2000.0 epoch (jd - 2451545.0).
var asteroidElements = map[string]orbitalElements{
	"ceres":  {N0: 80.329, I0: 10.593, W0: 73.597, A: 2.7675, E0: 0.07582, M0: 95.989, Md: 0.214089},
	"pallas": {N0: 173.096, I0: 34.841, W0: 310.049, A: 2.7726, E0: 0.23099, M0: 78.229, Md: 0.213490},
	"juno":   {N0: 169.851, I0: 12.982, W0: 248.410, A: 2.6691, E0: 0.25694, M0: 33.077, Md: 0.226018},
	"vesta":  {N0: 103.851, I0: 7.140, W0: 151.198, A: 2.3618, E0: 0.08874, M0: 20.864, Md: 0.271545},
	"chiron": {N0: 209.354, I0: 6.931, W0: 339.560, A: 13.6954, E0: 0.38154, M0: 27.608, Md: 0.019446},
}

// GeoCoord holds geocentric ecliptic longitude, ecliptic latitude, and equatorial declination (all in degrees).
type GeoCoord struct {
	Longitude   float64
	Latitude    float64
	Declination float64
}

// EclipticToDeclination converts ecliptic (lonDeg, latDeg) to equatorial declination in degrees for Julian Day jd.
func EclipticToDeclination(jd, lonDeg, latDeg float64) float64 {
	t := (jd - 2451545.0) / 36525.0
	eps := (23.439291 - 0.0130042*t) * deg2rad
	sinDecl := math.Sin(latDeg*deg2rad)*math.Cos(eps) +
		math.Cos(latDeg*deg2rad)*math.Sin(eps)*math.Sin(lonDeg*deg2rad)
	return math.Asin(math.Max(-1.0, math.Min(1.0, sinDecl))) * rad2deg
}

func sunAndPlutoHelio(d float64) (sunLon, xs, ys, plutoLon, xp, yp float64) {
	ws := 282.9404 + 4.70935e-5*d
	es := 0.016709 - 1.151e-9*d
	ms := NormalizeDeg(356.0470 + 0.9856002585*d)
	eAnomS := ms*deg2rad + es*math.Sin(ms*deg2rad)*(1.0+es*math.Cos(ms*deg2rad))
	xv := math.Cos(eAnomS) - es
	yv := math.Sqrt(1.0-es*es) * math.Sin(eAnomS)
	vs := math.Atan2(yv, xv) * rad2deg
	rs := math.Sqrt(xv*xv + yv*yv)
	sunLon = NormalizeDeg(vs + ws)
	xs = rs * math.Cos(sunLon*deg2rad)
	ys = rs * math.Sin(sunLon*deg2rad)

	s := 50.03 + 0.033459652*d
	p := 238.95 + 0.003968789*d
	plutoLon = NormalizeDeg(238.9508 + 0.00400703*d -
		19.799*math.Sin(p*deg2rad) + 19.848*math.Cos(p*deg2rad) +
		0.897*math.Sin(2*p*deg2rad) - 4.956*math.Cos(2*p*deg2rad) +
		0.610*math.Sin(3*p*deg2rad) + 1.211*math.Cos(3*p*deg2rad) -
		0.341*math.Sin(4*p*deg2rad) - 0.190*math.Cos(4*p*deg2rad) +
		0.128*math.Sin(5*p*deg2rad) - 0.034*math.Cos(5*p*deg2rad) -
		0.038*math.Sin(6*p*deg2rad) + 0.031*math.Cos(6*p*deg2rad) +
		0.020*math.Sin((s-p)*deg2rad) - 0.010*math.Cos((s-p)*deg2rad))
	plutoR := 40.72 +
		6.68*math.Sin(p*deg2rad) + 6.90*math.Cos(p*deg2rad) -
		1.18*math.Sin(2*p*deg2rad) - 0.03*math.Cos(2*p*deg2rad) +
		0.15*math.Sin(3*p*deg2rad) - 0.14*math.Cos(3*p*deg2rad)
	xp = plutoR * math.Cos(plutoLon*deg2rad)
	yp = plutoR * math.Sin(plutoLon*deg2rad)
	return
}

// ComputeHeliocentricLongitudes computes heliocentric ecliptic longitudes (Earth+Moon opposite the Sun).
func ComputeHeliocentricLongitudes(jd float64) map[string]float64 {
	d := jd - 2451543.5
	sunLon, _, _, plutoLon, _, _ := sunAndPlutoHelio(d)
	earthLon := NormalizeDeg(sunLon + 180.0)

	out := make(map[string]float64, len(Bodies))
	out["sun"] = earthLon
	out["moon"] = earthLon
	for id, el := range planetElements {
		xh, yh := helioXYZ(el, d)
		out[id] = NormalizeDeg(math.Atan2(yh, xh) * rad2deg)
	}
	out["pluto"] = plutoLon
	return out
}

// ComputeTropicalLongitudes computes approximate geocentric tropical ecliptic longitudes (degrees)
// for the 10 main bodies using J2000 Keplerian elements (Schlyter / Meeus low-precision).
func ComputeTropicalLongitudes(jd float64) map[string]float64 {
	d := jd - 2451543.5 // Days from 2000 Jan 0.0 UT
	sunLon, xs, ys, _, xp, yp := sunAndPlutoHelio(d)
	ms := NormalizeDeg(356.0470 + 0.9856002585*d)

	out := make(map[string]float64, len(Bodies))
	out["sun"] = sunLon

	// Moon
	nm := NormalizeDeg(125.1228 - 0.0529538083*d)
	im := 5.1454
	wm := NormalizeDeg(318.0634 + 0.1643573223*d)
	am := 60.2666 // Earth radii
	em := 0.054900
	mm := NormalizeDeg(115.3654 + 13.0649929509*d)
	moonLon, _ := helioToEcliptic(orbitalElements{
		N0: nm, I0: im, W0: wm, A: am, E0: em, M0: mm,
	}, 0)
	// Apply main Moon perturbations (evection, variation, annual equation)
	lm := NormalizeDeg(nm + wm + mm)
	dm := lm - sunLon
	fm := lm - nm
	moonLon += -1.274*math.Sin((mm-2*dm)*deg2rad) +
		0.658*math.Sin(2*dm*deg2rad) -
		0.186*math.Sin(ms*deg2rad) -
		0.059*math.Sin((2*mm-2*dm)*deg2rad) -
		0.057*math.Sin((mm-2*dm+ms)*deg2rad) +
		0.053*math.Sin((mm+2*dm)*deg2rad) +
		0.046*math.Sin((2*dm-ms)*deg2rad) +
		0.041*math.Sin((mm-ms)*deg2rad) -
		0.035*math.Sin(dm*deg2rad) -
		0.031*math.Sin((mm+ms)*deg2rad) -
		0.015*math.Sin((2*fm-2*dm)*deg2rad) +
		0.011*math.Sin((mm-4*dm)*deg2rad)
	out["moon"] = NormalizeDeg(moonLon)

	for id, el := range planetElements {
		xh, yh := helioXYZ(el, d)
		xg := xh + xs
		yg := yh + ys
		out[id] = NormalizeDeg(math.Atan2(yg, xg) * rad2deg)
	}

	out["pluto"] = NormalizeDeg(math.Atan2(yp+ys, xp+xs) * rad2deg)

	return out
}

// ComputeGeocentricCoords computes geocentric tropical longitude, latitude, and equatorial declination
// for the 10 main bodies and optionally Chiron + 4 major asteroids.
func ComputeGeocentricCoords(jd float64, includeAsteroids bool) map[string]GeoCoord {
	d := jd - 2451543.5
	sunLon, xs, ys, _, xp, yp := sunAndPlutoHelio(d)
	ms := NormalizeDeg(356.0470 + 0.9856002585*d)

	out := make(map[string]GeoCoord, 16)
	out["sun"] = GeoCoord{
		Longitude:   sunLon,
		Latitude:    0,
		Declination: EclipticToDeclination(jd, sunLon, 0),
	}

	// Moon
	nm := NormalizeDeg(125.1228 - 0.0529538083*d)
	im := 5.1454
	wm := NormalizeDeg(318.0634 + 0.1643573223*d)
	am := 60.2666
	em := 0.054900
	mm := NormalizeDeg(115.3654 + 13.0649929509*d)
	moonEl := orbitalElements{N0: nm, I0: im, W0: wm, A: am, E0: em, M0: mm}
	xm, ym, zm := helioXYZ3D(moonEl, 0)
	moonLon := NormalizeDeg(math.Atan2(ym, xm) * rad2deg)
	lm := NormalizeDeg(nm + wm + mm)
	dm := lm - sunLon
	fm := lm - nm
	moonLon += -1.274*math.Sin((mm-2*dm)*deg2rad) +
		0.658*math.Sin(2*dm*deg2rad) -
		0.186*math.Sin(ms*deg2rad) -
		0.059*math.Sin((2*mm-2*dm)*deg2rad) -
		0.057*math.Sin((mm-2*dm+ms)*deg2rad) +
		0.053*math.Sin((mm+2*dm)*deg2rad) +
		0.046*math.Sin((2*dm-ms)*deg2rad) +
		0.041*math.Sin((mm-ms)*deg2rad) -
		0.035*math.Sin(dm*deg2rad) -
		0.031*math.Sin((mm+ms)*deg2rad) -
		0.015*math.Sin((2*fm-2*dm)*deg2rad) +
		0.011*math.Sin((mm-4*dm)*deg2rad)
	moonLon = NormalizeDeg(moonLon)
	moonLat := math.Atan2(zm, math.Sqrt(xm*xm+ym*ym))*rad2deg - 0.173*math.Sin((fm-2*dm)*deg2rad)
	out["moon"] = GeoCoord{
		Longitude:   moonLon,
		Latitude:    moonLat,
		Declination: EclipticToDeclination(jd, moonLon, moonLat),
	}

	for id, el := range planetElements {
		xh, yh, zh := helioXYZ3D(el, d)
		xg, yg, zg := xh+xs, yh+ys, zh
		lon := NormalizeDeg(math.Atan2(yg, xg) * rad2deg)
		lat := math.Atan2(zg, math.Sqrt(xg*xg+yg*yg)) * rad2deg
		out[id] = GeoCoord{
			Longitude:   lon,
			Latitude:    lat,
			Declination: EclipticToDeclination(jd, lon, lat),
		}
	}

	// Pluto (Schlyter analytical heliocentric latitude)
	p := 238.95 + 0.003968789*d
	plutoLat := -3.9082 -
		5.453*math.Sin(p*deg2rad) - 14.975*math.Cos(p*deg2rad) +
		3.527*math.Sin(2*p*deg2rad) + 1.673*math.Cos(2*p*deg2rad) -
		1.051*math.Sin(3*p*deg2rad) + 0.328*math.Cos(3*p*deg2rad)
	plutoR := math.Sqrt(xp*xp + yp*yp)
	zp := plutoR * math.Sin(plutoLat*deg2rad)
	plutoGeoLon := NormalizeDeg(math.Atan2(yp+ys, xp+xs) * rad2deg)
	plutoGeoLat := math.Atan2(zp, math.Sqrt((xp+xs)*(xp+xs)+(yp+ys)*(yp+ys))) * rad2deg
	out["pluto"] = GeoCoord{
		Longitude:   plutoGeoLon,
		Latitude:    plutoGeoLat,
		Declination: EclipticToDeclination(jd, plutoGeoLon, plutoGeoLat),
	}

	if includeAsteroids {
		dJ2K := jd - 2451545.0
		for id, el := range asteroidElements {
			xh, yh, zh := helioXYZ3D(el, dJ2K)
			xg, yg, zg := xh+xs, yh+ys, zh
			lon := NormalizeDeg(math.Atan2(yg, xg) * rad2deg)
			lat := math.Atan2(zg, math.Sqrt(xg*xg+yg*yg)) * rad2deg
			out[id] = GeoCoord{
				Longitude:   lon,
				Latitude:    lat,
				Declination: EclipticToDeclination(jd, lon, lat),
			}
		}
	}

	return out
}

// FindSolarArcTime finds the UTC time before birthTime when the Sun was arcBackDeg degrees earlier in ecliptic longitude.
func FindSolarArcTime(birthTime time.Time, arcBackDeg float64) time.Time {
	natalSun := ComputeTropicalLongitudes(JulianDay(birthTime))["sun"]
	targetLon := NormalizeDeg(natalSun - arcBackDeg)
	approx := birthTime.UTC().Add(-time.Duration((arcBackDeg / 0.985647) * 24.0 * float64(time.Hour)))
	return FindSolarReturn(targetLon, approx)
}

// FindSolarReturn finds the exact UTC time near targetYear when the Sun returns to natalSunLon.
func FindSolarReturn(natalSunLon float64, approxTime time.Time) time.Time {
	t := approxTime.UTC()
	for iter := 0; iter < 12; iter++ {
		jd := JulianDay(t)
		sunLon := ComputeTropicalLongitudes(jd)["sun"]
		diff := natalSunLon - sunLon
		// Normalize diff to (-180, 180]
		for diff > 180 {
			diff -= 360
		}
		for diff <= -180 {
			diff += 360
		}
		if math.Abs(diff) < 1e-5 {
			break
		}
		// Sun moves ~0.9856 deg per day
		deltaHours := (diff / 0.985647) * 24.0
		t = t.Add(time.Duration(deltaHours * float64(time.Hour)))
	}
	return t
}

// FindLunarReturn finds the exact UTC time near approxTime when the Moon returns to natalMoonLon.
func FindLunarReturn(natalMoonLon float64, approxTime time.Time) time.Time {
	t := approxTime.UTC()
	for iter := 0; iter < 12; iter++ {
		jd := JulianDay(t)
		moonLon := ComputeTropicalLongitudes(jd)["moon"]
		diff := natalMoonLon - moonLon
		for diff > 180 {
			diff -= 360
		}
		for diff <= -180 {
			diff += 360
		}
		if math.Abs(diff) < 1e-4 {
			break
		}
		// Moon moves ~13.176358 deg per day
		deltaHours := (diff / 13.176358) * 24.0
		t = t.Add(time.Duration(deltaHours * float64(time.Hour)))
	}
	return t
}

// FixedStar represents a bright fixed star with its J2000 tropical ecliptic longitude.
type FixedStar struct {
	Name   string
	NameRu string
	LonJ2K float64
}

// BrightStars lists 24 classical fixed stars with J2000.0 tropical longitudes.
var BrightStars = []FixedStar{
	{Name: "Alpheratz", NameRu: "Альферац", LonJ2K: 14.31},
	{Name: "Algol", NameRu: "Алголь", LonJ2K: 56.17},
	{Name: "Alcyone", NameRu: "Альциона (Плеяды)", LonJ2K: 60.00},
	{Name: "Aldebaran", NameRu: "Альдебаран", LonJ2K: 69.79},
	{Name: "Rigel", NameRu: "Ригель", LonJ2K: 76.83},
	{Name: "Capella", NameRu: "Капелла", LonJ2K: 81.86},
	{Name: "Betelgeuse", NameRu: "Бетельгейзе", LonJ2K: 88.75},
	{Name: "Sirius", NameRu: "Сириус", LonJ2K: 104.08},
	{Name: "Castor", NameRu: "Кастор", LonJ2K: 110.24},
	{Name: "Pollux", NameRu: "Поллукс", LonJ2K: 113.22},
	{Name: "Procyon", NameRu: "Процион", LonJ2K: 115.79},
	{Name: "Regulus", NameRu: "Регул", LonJ2K: 149.83},
	{Name: "Denebola", NameRu: "Денебола", LonJ2K: 171.62},
	{Name: "Spica", NameRu: "Спика", LonJ2K: 203.84},
	{Name: "Arcturus", NameRu: "Арктур", LonJ2K: 204.23},
	{Name: "Alphecca", NameRu: "Альфекка", LonJ2K: 222.27},
	{Name: "Antares", NameRu: "Антарес", LonJ2K: 249.76},
	{Name: "Vega", NameRu: "Вега", LonJ2K: 285.32},
	{Name: "Altair", NameRu: "Альтаир", LonJ2K: 301.77},
	{Name: "Deneb Algedi", NameRu: "Денеб Альгеди", LonJ2K: 323.54},
	{Name: "Sadalsuud", NameRu: "Садальсууд", LonJ2K: 323.39},
	{Name: "Fomalhaut", NameRu: "Фомальгаут", LonJ2K: 333.86},
	{Name: "Deneb", NameRu: "Денеб", LonJ2K: 335.33},
	{Name: "Scheat", NameRu: "Шеат", LonJ2K: 359.37},
}

// StarLongitude returns the precessed tropical longitude of a fixed star for Julian Day jd.
func StarLongitude(s FixedStar, jd float64) float64 {
	yearsFromJ2000 := (jd - 2451545.0) / 365.25
	return NormalizeDeg(s.LonJ2K + yearsFromJ2000*(50.29/3600.0))
}

func helioToEcliptic(el orbitalElements, d float64) (float64, float64) {
	xh, yh := helioXYZ(el, d)
	return NormalizeDeg(math.Atan2(yh, xh) * rad2deg), math.Sqrt(xh*xh + yh*yh)
}

func helioXYZ(el orbitalElements, d float64) (float64, float64) {
	xh, yh, _ := helioXYZ3D(el, d)
	return xh, yh
}

func helioXYZ3D(el orbitalElements, d float64) (float64, float64, float64) {
	n := NormalizeDeg(el.N0 + el.Nd*d) * deg2rad
	i := (el.I0 + el.Id*d) * deg2rad
	w := NormalizeDeg(el.W0 + el.Wd*d) * deg2rad
	e := el.E0 + el.Ed*d
	m := NormalizeDeg(el.M0 + el.Md*d) * deg2rad

	// Solve Kepler's equation E - e*sin(E) = M iteratively
	eccAnom := m + e*math.Sin(m)*(1.0+e*math.Cos(m))
	for iter := 0; iter < 5; iter++ {
		delta := (eccAnom - e*math.Sin(eccAnom) - m) / (1.0 - e*math.Cos(eccAnom))
		eccAnom -= delta
	}

	xv := el.A * (math.Cos(eccAnom) - e)
	yv := el.A * math.Sqrt(1.0-e*e) * math.Sin(eccAnom)

	v := math.Atan2(yv, xv)
	r := math.Sqrt(xv*xv + yv*yv)

	xh := r * (math.Cos(n)*math.Cos(v+w) - math.Sin(n)*math.Sin(v+w)*math.Cos(i))
	yh := r * (math.Sin(n)*math.Cos(v+w) + math.Cos(n)*math.Sin(v+w)*math.Cos(i))
	zh := r * math.Sin(v+w) * math.Sin(i)
	return xh, yh, zh
}
