package algorithms

import (
	"math"
	"testing"
	"time"

	"astro-service/internal/astro"
	"astro-service/internal/domain"
)

func TestJulianDayJ2000(t *testing.T) {
	j2000 := time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC)
	jd := astro.JulianDay(j2000)
	if math.Abs(jd-2451545.0) > 1e-6 {
		t.Fatalf("expected JD 2451545.0, got %f", jd)
	}
}

func TestRegistryAndAlgorithms(t *testing.T) {
	reg := NewRegistry()
	list := reg.List()
	if len(list) != 28 {
		t.Fatalf("expected 28 algorithms, got %d", len(list))
	}

	ev := time.Date(2002, 7, 14, 9, 30, 0, 0, time.UTC)
	partner := time.Date(1994, 3, 8, 15, 0, 0, 0, time.UTC)
	input := domain.BirthInput{
		Date:        time.Date(1992, 7, 14, 9, 30, 0, 0, time.UTC),
		EventDate:   &ev,
		PartnerDate: &partner,
		HasTime:     true,
		Latitude:    55.7558,
		Longitude:   37.6173,
	}

	resMap := make(map[string]domain.ChartResult)
	for _, info := range list {
		alg, ok := reg.Get(info.ID)
		if !ok {
			t.Fatalf("algorithm %s not found", info.ID)
		}
		res, err := alg.Calculate(input)
		if err != nil {
			t.Fatalf("algorithm %s failed: %v", info.ID, err)
		}
		if info.ID == "avestan_globa" {
			if len(res.Positions) != 13 {
				t.Fatalf("expected 13 positions for avestan_globa, got %d", len(res.Positions))
			}
		} else if len(res.Positions) != 10 {
			t.Fatalf("expected 10 positions for %s, got %d", info.ID, len(res.Positions))
		}
		if len(res.Dispositors) != 10 {
			t.Fatalf("expected 10 dispositor links for %s, got %d", info.ID, len(res.Dispositors))
		}
		if len(res.Elements) != 4 || len(res.Modalities) != 3 {
			t.Fatalf("unexpected balance counts for %s", info.ID)
		}
		resMap[info.ID] = res
	}

	// Verify Tropical vs Sidereal Sun longitude differs by ~Lahiri ayanamsha (~23.7 deg in 1992)
	tropSun := resMap["tropical_equal"].Positions[0].Longitude
	sidSun := resMap["sidereal_lahiri"].Positions[0].Longitude
	diff := astro.NormalizeDeg(tropSun - sidSun)
	if diff < 23.0 || diff > 25.0 {
		t.Fatalf("expected tropical-sidereal Sun difference ~23.7 deg, got %f", diff)
	}

	// Verify Harmonic 5th Sun longitude equals 5 * tropical Sun mod 360
	harmSun := resMap["harmonic_5"].Positions[0].Longitude
	expectedHarm := astro.NormalizeDeg(tropSun * 5.0)
	if math.Abs(harmSun-expectedHarm) > 0.1 {
		t.Fatalf("expected harmonic Sun ~%f, got %f", expectedHarm, harmSun)
	}

	// Verify Solar chart puts Sun in House 1
	if resMap["tropical_solar"].Positions[0].House != 1 {
		t.Fatalf("expected Sun in House 1 for tropical_solar, got %d", resMap["tropical_solar"].Positions[0].House)
	}

	// Verify Heliocentric labels Sun slot as Земля opposite the tropical Sun (~180 deg)
	helioEarth := resMap["heliocentric"].Positions[0]
	if helioEarth.Name != "Земля" {
		t.Fatalf("expected Земля in heliocentric, got %s", helioEarth.Name)
	}
	helioDiff := math.Abs(astro.NormalizeDeg(helioEarth.Longitude-tropSun) - 180.0)
	if helioDiff > 0.2 {
		t.Fatalf("expected heliocentric Earth ~180 deg from tropical Sun, diff=%f", helioDiff)
	}

	// Verify Formula Dushi has at least one planet in the center
	hasCenter := false
	for _, d := range resMap["formula_dushi"].Dispositors {
		if d.InCenter {
			hasCenter = true
			break
		}
	}
	if !hasCenter {
		t.Fatal("expected at least one planet in center for formula_dushi")
	}

	// Verify Direction 1 deg = 1 yr shifts Sun by ~10 deg over 10 years
	dirSun := resMap["direction_1deg"].Positions[0].Longitude
	dirDiff := astro.NormalizeDeg(dirSun - tropSun)
	if math.Abs(dirDiff-10.0) > 0.1 {
		t.Fatalf("expected ~10 deg direction shift over 10 years, got %f", dirDiff)
	}

	// Verify Solar Return has Sun at the same longitude as natal Sun
	srSun := resMap["solar_return"].Positions[0].Longitude
	srDiff := math.Abs(astro.NormalizeDeg(srSun - tropSun))
	if srDiff > 0.05 && math.Abs(srDiff-360.0) > 0.05 {
		t.Fatalf("expected solar_return Sun to match natal Sun (%f), got %f", tropSun, srSun)
	}

	// Verify Synastry populates both charts and cross-aspects
	syn := resMap["synastry"]
	if len(syn.NatalPositions) != 10 || len(syn.Positions) != 10 {
		t.Fatalf("expected 10 natal and 10 partner positions for synastry")
	}

	// Verify TimeUnknown omits HouseCusps and sets House=0
	plac, _ := reg.Get("tropical_placidus")
	unknownRes, err := plac.Calculate(domain.BirthInput{
		Date:        time.Date(1992, 7, 14, 12, 0, 0, 0, time.UTC),
		TimeUnknown: true,
	})
	if err != nil {
		t.Fatalf("Calculate with TimeUnknown failed: %v", err)
	}
	if len(unknownRes.HouseCusps) != 0 || unknownRes.Positions[0].House != 0 {
		t.Fatalf("expected no HouseCusps and House=0 when TimeUnknown=true")
	}

	// Verify Lunar Return has Moon at the same longitude as natal Moon
	natalMoon := resMap["tropical_equal"].Positions[1].Longitude
	lrMoon := resMap["lunar_return"].Positions[1].Longitude
	lrDiff := math.Abs(astro.NormalizeDeg(lrMoon - natalMoon))
	if lrDiff > 0.1 && math.Abs(lrDiff-360.0) > 0.1 {
		t.Fatalf("expected lunar_return Moon to match natal Moon (%f), got %f", natalMoon, lrMoon)
	}

	// Verify TraditionalInfo is populated
	trop := resMap["tropical_equal"]
	if trop.Traditional == nil || trop.Traditional.Sect == "" || trop.Traditional.MoonPhase == "" || trop.Traditional.ProfectionHouse == 0 {
		t.Fatalf("expected TraditionalInfo to be populated, got %+v", trop.Traditional)
	}
	if len(resMap["composite"].Positions) != 10 || len(resMap["davison"].Positions) != 10 {
		t.Fatal("expected 10 positions for composite and davison")
	}
	if trop.Shape == nil || len(trop.DominantPlanets) != 3 || len(trop.DominantSigns) != 3 {
		t.Fatalf("expected Shape and top-3 dominants, got shape=%+v planets=%d signs=%d", trop.Shape, len(trop.DominantPlanets), len(trop.DominantSigns))
	}
	if len(resMap["tropical_koch"].HouseCusps) != 12 {
		t.Fatal("expected 12 house cusps for tropical_koch")
	}
}

func TestStructureDetectors(t *testing.T) {
	// Synthetic Grand Trine (0, 120, 240) + T-Square (10, 190, 100)
	pos := []domain.PlanetPosition{
		{ID: "sun", Name: "Солнце", Symbol: "☉", Longitude: 0, House: 1},
		{ID: "moon", Name: "Луна", Symbol: "☽", Longitude: 120, House: 5},
		{ID: "jupiter", Name: "Юпитер", Symbol: "♃", Longitude: 240, House: 9},
		{ID: "mars", Name: "Марс", Symbol: "♂", Longitude: 10, House: 1},
		{ID: "saturn", Name: "Сатурн", Symbol: "♄", Longitude: 190, House: 7},
		{ID: "uranus", Name: "Уран", Symbol: "♅", Longitude: 100, House: 4},
	}
	patterns := DetectAspectPatterns(pos)
	hasTrine, hasTSquare := false, false
	for _, p := range patterns {
		if p.Code == "grand_trine" {
			hasTrine = true
		}
		if p.Code == "t_square" {
			hasTSquare = true
		}
	}
	if !hasTrine || !hasTSquare {
		t.Fatalf("expected grand_trine and t_square, got %+v", patterns)
	}

	hem := ComputeHemispheres(pos)
	if hem == nil || hem.East+hem.West != 6 || hem.North+hem.South != 6 {
		t.Fatalf("unexpected hemispheres: %+v", hem)
	}
}

func TestZeroDateError(t *testing.T) {
	reg := NewRegistry()
	alg, _ := reg.Get("tropical_equal")
	if _, err := alg.Calculate(domain.BirthInput{}); err == nil {
		t.Fatal("expected error on zero birth date")
	}
}
