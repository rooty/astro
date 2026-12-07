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
	if len(list) != 36 {
		t.Fatalf("expected 36 algorithms, got %d", len(list))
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
		} else if info.ID == "tropical_asteroids" {
			if len(res.Positions) != 15 {
				t.Fatalf("expected 15 positions for tropical_asteroids, got %d", len(res.Positions))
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

func TestDeclinationAndOOB(t *testing.T) {
	// Summer solstice: Sun declination should be near +23.44 deg (within 23.5 deg, not OOB)
	jdSolstice := astro.JulianDay(time.Date(2000, 6, 21, 1, 48, 0, 0, time.UTC))
	coords := astro.ComputeGeocentricCoords(jdSolstice, true)
	if math.Abs(coords["sun"].Declination-23.44) > 0.3 {
		t.Fatalf("expected Sun declination ~+23.44 at solstice, got %f", coords["sun"].Declination)
	}
	if _, ok := coords["chiron"]; !ok {
		t.Fatal("expected chiron in ComputeGeocentricCoords when includeAsteroids=true")
	}

	// Test ComputeDeclinationAspects
	pos := []domain.PlanetPosition{
		{ID: "sun", Name: "Солнце", Declination: 15.2},
		{ID: "moon", Name: "Луна", Declination: 15.6},
		{ID: "mars", Name: "Марс", Declination: -15.4},
	}
	da := ComputeDeclinationAspects(pos, 1.0)
	if len(da) < 2 {
		t.Fatalf("expected parallel and contra-parallel, got %+v", da)
	}
}

func TestRarePatternsAndConjunctionFolding(t *testing.T) {
	// Conjunction folding: Sun (0) + Mercury (2) conjunct at vertex 0 of Grand Trine (0, 120, 240)
	foldedPos := []domain.PlanetPosition{
		{ID: "sun", Name: "Солнце", Longitude: 0},
		{ID: "mercury", Name: "Меркурий", Longitude: 2},
		{ID: "moon", Name: "Луна", Longitude: 120},
		{ID: "jupiter", Name: "Юпитер", Longitude: 240},
	}
	foldedPatterns := DetectAspectPatterns(foldedPos)
	trineCount := 0
	for _, p := range foldedPatterns {
		if p.Code == "grand_trine" {
			trineCount++
		}
	}
	if trineCount != 1 {
		t.Fatalf("expected 1 folded grand_trine, got %d (%+v)", trineCount, foldedPatterns)
	}

	// Cradle: 0, 60, 120, 180
	cradlePos := []domain.PlanetPosition{
		{ID: "sun", Name: "Солнце", Longitude: 0},
		{ID: "moon", Name: "Луна", Longitude: 60},
		{ID: "venus", Name: "Венера", Longitude: 120},
		{ID: "mars", Name: "Марс", Longitude: 180},
	}
	hasCradle := false
	for _, p := range DetectAspectPatterns(cradlePos) {
		if p.Code == "cradle" {
			hasCradle = true
		}
	}
	if !hasCradle {
		t.Fatal("expected cradle pattern for 0, 60, 120, 180")
	}

	// Grand Sextile: 0, 60, 120, 180, 240, 300
	sextilePos := []domain.PlanetPosition{
		{ID: "sun", Name: "Солнце", Longitude: 0},
		{ID: "moon", Name: "Луна", Longitude: 60},
		{ID: "mercury", Name: "Меркурий", Longitude: 120},
		{ID: "venus", Name: "Венера", Longitude: 180},
		{ID: "mars", Name: "Марс", Longitude: 240},
		{ID: "jupiter", Name: "Юпитер", Longitude: 300},
	}
	hasGS := false
	for _, p := range DetectAspectPatterns(sextilePos) {
		if p.Code == "grand_sextile" {
			hasGS = true
		}
	}
	if !hasGS {
		t.Fatal("expected grand_sextile pattern")
	}

	// Grand Quintile: 0, 72, 144, 216, 288
	quintPos := []domain.PlanetPosition{
		{ID: "sun", Name: "Солнце", Longitude: 0},
		{ID: "moon", Name: "Луна", Longitude: 72},
		{ID: "mercury", Name: "Меркурий", Longitude: 144},
		{ID: "venus", Name: "Венера", Longitude: 216},
		{ID: "mars", Name: "Марс", Longitude: 288},
	}
	hasGQ := false
	for _, p := range DetectAspectPatterns(quintPos) {
		if p.Code == "grand_quintile" {
			hasGQ = true
		}
	}
	if !hasGQ {
		t.Fatal("expected grand_quintile pattern")
	}
}

func TestMutualReceptionsVedicAndHumanDesign(t *testing.T) {
	// Mutual reception: Sun in Aries (0) + Mars in Leo (4)
	mr := ComputeMutualReceptions([]domain.PlanetPosition{
		{ID: "sun", Name: "Солнце", SignIndex: 0, SignName: "Овен"},
		{ID: "mars", Name: "Марс", SignIndex: 4, SignName: "Лев"},
	})
	if len(mr) != 1 {
		t.Fatalf("expected 1 mutual reception, got %+v", mr)
	}

	// Vedic: Nakshatra, Vimshottari Dasha, Ashtakoota
	birth := time.Date(1992, 7, 14, 9, 30, 0, 0, time.UTC)
	ev := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	partner := time.Date(1994, 3, 8, 15, 0, 0, 0, time.UTC)
	v := ComputeVedicInfo(birth, ev, &partner)
	if v == nil || v.MoonNakshatra == "" || v.Mahadasha == "" || v.Antardasha == "" {
		t.Fatalf("expected VedicInfo populated, got %+v", v)
	}
	if v.AshtakootaMax != 36 || len(v.Kootas) != 8 || v.AshtakootaScore < 0 || v.AshtakootaScore > 36 {
		t.Fatalf("unexpected Ashtakoota result: %+v", v)
	}

	// Human Design: Gate 25 spans 0° Aries; Design Sun is 88° earlier than Birth Sun
	g0, l0 := GateAndLine(0.0)
	if g0 != 25 || l0 < 1 || l0 > 6 {
		t.Fatalf("expected Gate 25 at 0° Aries, got %d.%d", g0, l0)
	}
	hd := ComputeHumanDesign(birth)
	if hd == nil || len(hd.Personality) != 13 || len(hd.Design) != 13 {
		t.Fatalf("expected 13 Personality and 13 Design gates, got %+v", hd)
	}
	bSun := astro.ComputeTropicalLongitudes(astro.JulianDay(birth))["sun"]
	dSun := astro.ComputeTropicalLongitudes(astro.JulianDay(hd.DesignTime))["sun"]
	arc := astro.NormalizeDeg(bSun - dSun)
	if math.Abs(arc-88.0) > 0.05 {
		t.Fatalf("expected 88.0 deg solar arc for DesignTime, got %f", arc)
	}
}

func TestDestinyMatrixExact19920714(t *testing.T) {
	birth := time.Date(1992, 7, 14, 9, 30, 0, 0, time.UTC)
	ev := time.Date(2026, 7, 20, 12, 0, 0, 0, time.UTC) // 34 yrs, 6 days after birthday (solar window!)
	m := ComputeDestinyMatrix(birth, "1992-07-14", ev)

	if m.A != 14 || m.B != 7 || m.C != 21 || m.D != 6 || m.Center != 12 {
		t.Fatalf("personal square mismatch: A=%d B=%d C=%d D=%d Center=%d", m.A, m.B, m.C, m.D, m.Center)
	}
	if m.E != 21 || m.F != 10 || m.G != 9 || m.H != 20 {
		t.Fatalf("ancestral square mismatch: E=%d F=%d G=%d H=%d", m.E, m.F, m.G, m.H)
	}
	if m.A1 != 22 || m.A2 != 8 || m.A3 != 20 || m.B1 != 8 || m.B2 != 19 || m.B3 != 4 {
		t.Fatalf("left/top ray mismatch: A1..3=%d,%d,%d B1..3=%d,%d,%d", m.A1, m.A2, m.A3, m.B1, m.B2, m.B3)
	}
	if m.C1 != 9 || m.C2 != 6 || m.D1 != 6 || m.D2 != 18 {
		t.Fatalf("right/bottom ray mismatch: C1=%d C2=%d D1=%d D2=%d", m.C1, m.C2, m.D1, m.D2)
	}
	if m.LoveN != 6 || m.BalanceM != 6 || m.MoneyO != 12 {
		t.Fatalf("love/money diagonal mismatch: LoveN=%d BalanceM=%d MoneyO=%d", m.LoveN, m.BalanceM, m.MoneyO)
	}
	if m.AncestralPower != 6 || m.InnerPowerCode != "12 — 6 — 18" {
		t.Fatalf("ancestral power mismatch: %d, %q", m.AncestralPower, m.InnerPowerCode)
	}
	if m.Sky != 13 || m.Earth != 8 || m.Purpose1 != 21 || m.MaleLine != 3 || m.FemaleLine != 3 || m.Purpose2 != 6 || m.Purpose3 != 9 || m.Purpose4 != 15 {
		t.Fatalf("purposes mismatch: %+v", m)
	}
	if len(m.Chakras) != 7 || m.TotalPhysics != 4 || m.TotalEnergy != 11 || m.TotalEmotions != 6 {
		t.Fatalf("chakras total mismatch: len=%d P=%d E=%d Em=%d", len(m.Chakras), m.TotalPhysics, m.TotalEnergy, m.TotalEmotions)
	}
	// Check 10..20 year perimeter sector (nodes 8..15): 21, 7, 4, 14, 10, 9, 17, 6
	expectedSec := []int{21, 7, 4, 14, 10, 9, 17, 6}
	for k, exp := range expectedSec {
		if m.YearNodes[8+k].Arcana != exp {
			t.Fatalf("sector 10..20 node %d expected %d, got %d", k, exp, m.YearNodes[8+k].Arcana)
		}
	}
	if m.PeriodE3 != Reduce22(m.PeriodE1+m.PeriodE2) {
		t.Fatalf("period triad mismatch: %d + %d != %d", m.PeriodE1, m.PeriodE2, m.PeriodE3)
	}
	if m.SolarWindowNotice == "" || len(m.Triggers) == 0 {
		t.Fatalf("expected solar window notice and triggers (18 arcana in D2), got solar=%q triggers=%v", m.SolarWindowNotice, m.Triggers)
	}

	partner := time.Date(1994, 3, 8, 12, 0, 0, 0, time.UTC)
	compat := ComputeDestinyMatrixCompat(birth, "1992-07-14", partner, "1994-03-08", ev)
	if !compat.IsCompatibility || len(compat.CompatContexts) != 3 {
		t.Fatalf("expected 3 compatibility contexts, got %+v", compat.CompatContexts)
	}
}

func TestAstrocartoBaZiAndPythagoras(t *testing.T) {
	birth := time.Date(1992, 7, 14, 9, 30, 0, 0, time.UTC)

	ac := ComputeAstrocartography(birth)
	if ac == nil || len(ac.Lines) < 20 || len(ac.TopCities) == 0 {
		t.Fatalf("unexpected astrocartography output: %+v", ac)
	}

	// BaZi Day Pillar on 2000-01-01 must be 戊午 (Earth Yang / Horse)
	bz2k := ComputeBaZi(time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC), "2000-01-01", false)
	if bz2k == nil || len(bz2k.Pillars) != 4 {
		t.Fatalf("expected 4 BaZi pillars, got %+v", bz2k)
	}
	if bz2k.Pillars[2].Stem != "戊 У" || bz2k.Pillars[2].Branch != "午 У" {
		t.Fatalf("expected 2000-01-01 Day Pillar 戊 У / 午 У, got %s / %s", bz2k.Pillars[2].Stem, bz2k.Pillars[2].Branch)
	}

	py := ComputePythagoras(birth, "1992-07-14", "Виталий")
	if py == nil || len(py.Cells) != 9 || len(py.Lines) != 8 || len(py.FateCurve) != 7 || py.NameNumber == 0 {
		t.Fatalf("unexpected Pythagoras output: %+v", py)
	}
}
