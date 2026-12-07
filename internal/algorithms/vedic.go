package algorithms

import (
	"math"
	"time"

	"astro-service/internal/astro"
	"astro-service/internal/domain"
)

type nakshatraSpec struct {
	Name string
	Lord string
}

var nakshatraTable = [27]nakshatraSpec{
	{Name: "Ашвини", Lord: "Кету"},
	{Name: "Бхарани", Lord: "Венера"},
	{Name: "Криттика", Lord: "Солнце"},
	{Name: "Рохини", Lord: "Луна"},
	{Name: "Мригашира", Lord: "Марс"},
	{Name: "Ардра", Lord: "Раху"},
	{Name: "Пунарвасу", Lord: "Юпитер"},
	{Name: "Пушья", Lord: "Сатурн"},
	{Name: "Ашлеша", Lord: "Меркурий"},
	{Name: "Магха", Lord: "Кету"},
	{Name: "Пурва Пхалгуни", Lord: "Венера"},
	{Name: "Уттара Пхалгуни", Lord: "Солнце"},
	{Name: "Хаста", Lord: "Луна"},
	{Name: "Читра", Lord: "Марс"},
	{Name: "Свати", Lord: "Раху"},
	{Name: "Вишакха", Lord: "Юпитер"},
	{Name: "Анурадха", Lord: "Сатурн"},
	{Name: "Джйештха", Lord: "Меркурий"},
	{Name: "Мула", Lord: "Кету"},
	{Name: "Пурва Ашадха", Lord: "Венера"},
	{Name: "Уттара Ашадха", Lord: "Солнце"},
	{Name: "Шравана", Lord: "Луна"},
	{Name: "Дхаништха", Lord: "Марс"},
	{Name: "Шатабхиша", Lord: "Раху"},
	{Name: "Пурва Бхадрапада", Lord: "Юпитер"},
	{Name: "Уттара Бхадрапада", Lord: "Сатурн"},
	{Name: "Ревати", Lord: "Меркурий"},
}

var dashaLords = [9]string{
	"Кету", "Венера", "Солнце", "Луна", "Марс", "Раху", "Юпитер", "Сатурн", "Меркурий",
}

var dashaYears = [9]float64{
	7, 20, 6, 10, 7, 18, 16, 19, 17,
}

// NakshatraAt returns the Nakshatra name, Pada (1..4), Vimshottari lord, and 0-based index (0..26) for a sidereal longitude.
func NakshatraAt(siderealLon float64) (name string, pada int, lord string, idx int) {
	const span = 360.0 / 27.0
	norm := astro.NormalizeDeg(siderealLon)
	idx = int(norm/span) % 27
	pada = int(math.Mod(norm, span)/(span/4.0)) + 1
	if pada < 1 {
		pada = 1
	} else if pada > 4 {
		pada = 4
	}
	spec := nakshatraTable[idx]
	return spec.Name, pada, spec.Lord, idx
}

const tropicalYearHours = 365.2425 * 24.0

// ComputeVedicInfo computes Moon Nakshatra, active Vimshottari Mahadasha/Antardasha at eventTime,
// and 36-point Ashtakoota compatibility when partnerTime is provided.
func ComputeVedicInfo(birthTime, eventTime time.Time, partnerTime *time.Time) *domain.VedicInfo {
	natalJD := astro.JulianDay(birthTime.UTC())
	tropMoon := astro.ComputeTropicalLongitudes(natalJD)["moon"]
	sidMoon := astro.NormalizeDeg(tropMoon - astro.LahiriAyanamsha(natalJD))
	nakName, pada, lord, nakIdx := NakshatraAt(sidMoon)

	const span = 360.0 / 27.0
	fraction := math.Mod(sidMoon, span) / span
	startLord := nakIdx % 9

	curStart := birthTime.UTC().Add(-time.Duration(fraction * dashaYears[startLord] * tropicalYearHours * float64(time.Hour)))
	target := eventTime.UTC()
	if target.Before(birthTime.UTC()) {
		target = birthTime.UTC()
	}

	mLord := startLord
	mStart := curStart
	var mEnd time.Time
	for i := 0; i < 40; i++ {
		mEnd = mStart.Add(time.Duration(dashaYears[mLord] * tropicalYearHours * float64(time.Hour)))
		if target.Before(mEnd) {
			break
		}
		mStart = mEnd
		mLord = (mLord + 1) % 9
	}

	// Find active Antardasha inside [mStart, mEnd)
	aStart := mStart
	var aEnd time.Time
	aLord := mLord
	mYears := dashaYears[mLord]
	for k := 0; k < 9; k++ {
		sub := (mLord + k) % 9
		subYears := (mYears * dashaYears[sub]) / 120.0
		aEnd = aStart.Add(time.Duration(subYears * tropicalYearHours * float64(time.Hour)))
		if target.Before(aEnd) || k == 8 {
			aLord = sub
			break
		}
		aStart = aEnd
	}

	info := &domain.VedicInfo{
		MoonNakshatra:  nakName,
		MoonPada:       pada,
		MoonLord:       lord,
		Mahadasha:      dashaLords[mLord],
		MahadashaStart: mStart.Format("2006-01-02"),
		MahadashaEnd:   mEnd.Format("2006-01-02"),
		Antardasha:     dashaLords[aLord],
		AntardashaEnd:  aEnd.Format("2006-01-02"),
	}

	if partnerTime != nil && !partnerTime.IsZero() {
		pJD := astro.JulianDay(partnerTime.UTC())
		pTropMoon := astro.ComputeTropicalLongitudes(pJD)["moon"]
		pSidMoon := astro.NormalizeDeg(pTropMoon - astro.LahiriAyanamsha(pJD))
		_, _, _, pNakIdx := NakshatraAt(pSidMoon)

		rashi1 := int(sidMoon/30.0) % 12
		rashi2 := int(pSidMoon/30.0) % 12
		kootas, total, verdict := computeAshtakoota(rashi1, nakIdx, rashi2, pNakIdx)
		info.Kootas = kootas
		info.AshtakootaScore = total
		info.AshtakootaMax = 36
		info.AshtakootaVerdict = verdict
	}

	return info
}

func computeAshtakoota(rashi1, nak1, rashi2, nak2 int) ([]domain.KootaItem, float64, string) {
	// 1. Varna (max 1): Water=4 (Brahmin), Fire=3 (Kshatriya), Earth=2 (Vaishya), Air=1 (Shudra)
	varnaOf := func(r int) int {
		switch r % 4 {
		case 3:
			return 4
		case 0:
			return 3
		case 1:
			return 2
		default:
			return 1
		}
	}
	var varnaScore float64
	if varnaOf(rashi1) >= varnaOf(rashi2) {
		varnaScore = 1
	}

	// 2. Vashya (max 2)
	vashyaGroup := [12]int{0, 0, 1, 2, 3, 1, 1, 4, 5, 0, 1, 2}
	vg1, vg2 := vashyaGroup[rashi1], vashyaGroup[rashi2]
	var vashyaScore float64
	if vg1 == vg2 {
		vashyaScore = 2
	} else if (vg1 == 1 && (vg2 == 0 || vg2 == 2)) || (vg2 == 1 && (vg1 == 0 || vg1 == 2)) {
		vashyaScore = 1
	}

	// 3. Tara (max 3)
	t1 := ((nak2 - nak1 + 27) % 27) % 9
	t2 := ((nak1 - nak2 + 27) % 27) % 9
	var taraScore float64
	if t1 != 2 && t1 != 4 && t1 != 6 {
		taraScore += 1.5
	}
	if t2 != 2 && t2 != 4 && t2 != 6 {
		taraScore += 1.5
	}

	// 4. Yoni (max 4): 0..13 animal archetypes
	yoniMap := [27]int{0, 1, 2, 3, 3, 4, 5, 2, 5, 6, 6, 7, 8, 9, 8, 9, 10, 10, 4, 11, 12, 11, 13, 0, 13, 7, 1}
	y1, y2 := yoniMap[nak1], yoniMap[nak2]
	enemyYoni := func(a, b int) bool {
		if a > b {
			a, b = b, a
		}
		return (a == 0 && b == 8) || (a == 1 && b == 13) || (a == 2 && b == 11) ||
			(a == 3 && b == 12) || (a == 4 && b == 10) || (a == 5 && b == 6) || (a == 7 && b == 9)
	}
	yoniScore := 2.0
	if y1 == y2 {
		yoniScore = 4.0
	} else if enemyYoni(y1, y2) {
		yoniScore = 0.0
	}

	// 5. Graha Maitri (max 5): traditional sign lords (0=Sun,1=Moon,2=Mars,3=Merc,4=Jup,5=Ven,6=Sat)
	lordOf := [12]int{2, 5, 3, 1, 0, 3, 5, 2, 4, 6, 6, 4}
	// Relation: 1=friend, 0=neutral, -1=enemy
	rel := [7][7]int{
		{1, 1, 1, 0, 1, -1, -1},   // Sun
		{1, 1, 0, 1, 0, 0, 0},     // Moon
		{1, 1, 1, -1, 1, 0, 0},    // Mars
		{1, -1, 0, 1, 0, 1, 0},    // Mercury
		{1, 1, 1, -1, 1, -1, 0},   // Jupiter
		{-1, -1, 0, 1, 0, 1, 1},   // Venus
		{-1, -1, -1, 1, 0, 1, 1},  // Saturn
	}
	l1, l2 := lordOf[rashi1], lordOf[rashi2]
	r12, r21 := rel[l1][l2], rel[l2][l1]
	var maitriScore float64
	switch {
	case l1 == l2 || (r12 == 1 && r21 == 1):
		maitriScore = 5
	case (r12 == 1 && r21 == 0) || (r12 == 0 && r21 == 1):
		maitriScore = 4
	case r12 == 0 && r21 == 0:
		maitriScore = 3
	case (r12 == 1 && r21 == -1) || (r12 == -1 && r21 == 1):
		maitriScore = 1
	default:
		maitriScore = 0
	}

	// 6. Gana (max 6): 0=Deva, 1=Manushya, 2=Rakshasa
	ganaMap := [27]int{0, 1, 2, 1, 0, 1, 0, 0, 2, 2, 1, 1, 0, 2, 0, 2, 0, 2, 2, 1, 1, 0, 2, 2, 1, 1, 0}
	g1, g2 := ganaMap[nak1], ganaMap[nak2]
	var ganaScore float64
	if g1 == g2 {
		ganaScore = 6
	} else if (g1 == 0 && g2 == 1) || (g1 == 1 && g2 == 0) {
		ganaScore = 5
	} else if (g1 == 0 && g2 == 2) || (g1 == 2 && g2 == 0) {
		ganaScore = 1
	}

	// 7. Bhakoot (max 7)
	dist := ((rashi2 - rashi1 + 12) % 12) + 1
	bhakootScore := 7.0
	if (dist == 2 || dist == 12 || dist == 5 || dist == 9 || dist == 6 || dist == 8) && l1 != l2 {
		bhakootScore = 0.0
	}

	// 8. Nadi (max 8): 0=Adi, 1=Madhya, 2=Antya
	nadiMap := [27]int{0, 1, 2, 2, 1, 0, 0, 1, 2, 0, 1, 2, 2, 1, 0, 0, 1, 2, 0, 1, 2, 2, 1, 0, 0, 1, 2}
	var nadiScore float64
	if nadiMap[nak1] != nadiMap[nak2] {
		nadiScore = 8
	}

	kootas := []domain.KootaItem{
		{Name: "Варна", Score: varnaScore, Max: 1},
		{Name: "Вашья", Score: vashyaScore, Max: 2},
		{Name: "Тара", Score: taraScore, Max: 3},
		{Name: "Йони", Score: yoniScore, Max: 4},
		{Name: "Граха Майтри", Score: maitriScore, Max: 5},
		{Name: "Гана", Score: ganaScore, Max: 6},
		{Name: "Бхакут", Score: bhakootScore, Max: 7},
		{Name: "Нади", Score: nadiScore, Max: 8},
	}
	total := varnaScore + vashyaScore + taraScore + yoniScore + maitriScore + ganaScore + bhakootScore + nadiScore
	verdict := "Сложная совместимость (требует проработки)"
	if total >= 28 {
		verdict = "Отличная совместимость"
	} else if total >= 18 {
		verdict = "Гармоничная совместимость"
	}
	return kootas, total, verdict
}
