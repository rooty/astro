package forecasts

import (
	"testing"
	"time"
)

func TestCalculateEasternNumerology_DeterministicCycles(t *testing.T) {
	birth := time.Date(1992, 7, 14, 9, 30, 0, 0, time.UTC)
	target := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)

	res := CalculateEasternNumerology(EasternNumerologyRequest{
		BirthDate:      birth,
		LocalBirthDate: "1992-07-14",
		TargetDate:     target,
		PersonName:     "Анна",
	})

	if res.BirthDateStr != "1992-07-14" {
		t.Fatalf("unexpected birth date str: %s", res.BirthDateStr)
	}
	if res.TargetDateStr != "2026-12-12" {
		t.Fatalf("unexpected target date str: %s", res.TargetDateStr)
	}
	if res.Age != 34 {
		t.Fatalf("expected age 34, got %d", res.Age)
	}

	// 14 (5) + 7 (7) + 2026 (10 -> 1) = 13 -> 4
	if res.Numerology.PersonalYear.Number != 4 {
		t.Errorf("expected PersonalYear 4, got %d", res.Numerology.PersonalYear.Number)
	}
	// 4 + 12 (3) = 7
	if res.Numerology.PersonalMonth.Number != 7 {
		t.Errorf("expected PersonalMonth 7, got %d", res.Numerology.PersonalMonth.Number)
	}
	// 7 + 12 (3) = 10 -> 1
	if res.Numerology.PersonalDay.Number != 1 {
		t.Errorf("expected PersonalDay 1, got %d", res.Numerology.PersonalDay.Number)
	}
	if res.Numerology.YearArcana.Number < 1 || res.Numerology.YearArcana.Number > 22 {
		t.Errorf("YearArcana out of range: %d", res.Numerology.YearArcana.Number)
	}
	if res.Numerology.Pythagoras == nil || res.Numerology.Pythagoras.NameNumber == 0 {
		t.Errorf("expected Pythagoras with NameNumber populated")
	}
	if res.Numerology.DestinyMatrix == nil || res.Numerology.DestinyMatrix.Center == 0 {
		t.Errorf("expected DestinyMatrix populated")
	}

	if len(res.Numerology.Pinnacles) != 4 {
		t.Fatalf("expected 4 pinnacles, got %d", len(res.Numerology.Pinnacles))
	}
	activeCount := 0
	for _, p := range res.Numerology.Pinnacles {
		if p.Active {
			activeCount++
		}
	}
	if activeCount != 1 {
		t.Errorf("expected exactly 1 active pinnacle, got %d", activeCount)
	}
}

func TestCalculateEasternNumerology_EasternCycles(t *testing.T) {
	birth := time.Date(1988, 11, 3, 14, 0, 0, 0, time.UTC)
	target := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)

	res := CalculateEasternNumerology(EasternNumerologyRequest{
		BirthDate:      birth,
		LocalBirthDate: "1988-11-03",
		TargetDate:     target,
	})

	if res.Eastern.NatalBaZi == nil || len(res.Eastern.NatalBaZi.Pillars) != 4 {
		t.Fatalf("expected 4 natal BaZi pillars")
	}
	if res.Eastern.TargetBaZi == nil || len(res.Eastern.TargetBaZi.Pillars) < 3 {
		t.Fatalf("expected target BaZi pillars")
	}
	if len(res.Eastern.Interactions) != 3 {
		t.Fatalf("expected 3 BaZi interactions, got %d", len(res.Eastern.Interactions))
	}

	// Flying Stars 2026 -> Annual Center Star = 1
	fs := res.Eastern.FlyingStars
	if fs.SolarYear != 2026 {
		t.Errorf("expected SolarYear 2026, got %d", fs.SolarYear)
	}
	if fs.AnnualCenterStar != 1 {
		t.Errorf("expected AnnualCenterStar 1 for 2026, got %d", fs.AnnualCenterStar)
	}
	if fs.MonthlyCenterStar < 1 || fs.MonthlyCenterStar > 9 {
		t.Errorf("MonthlyCenterStar out of range: %d", fs.MonthlyCenterStar)
	}
	if len(fs.Palaces) != 9 {
		t.Fatalf("expected 9 Lo Shu palaces, got %d", len(fs.Palaces))
	}

	// Qi Men Dun Jia
	qm := res.Eastern.QiMen
	if qm.DunType == "" || qm.DailyBestDirection == "" || qm.DailyAvoidDirection == "" {
		t.Errorf("expected QiMen fields populated: %+v", qm)
	}
	if qm.JuNumber < 1 || qm.JuNumber > 9 {
		t.Errorf("JuNumber out of range: %d", qm.JuNumber)
	}
	if len(qm.HourlyWindows) != 8 {
		t.Errorf("expected 8 hourly QiMen windows, got %d", len(qm.HourlyWindows))
	}
}

func TestCalculateEasternNumerology_ZeroDatesAndUnknownTime(t *testing.T) {
	res := CalculateEasternNumerology(EasternNumerologyRequest{
		TimeUnknown: true,
	})
	if res.BirthDateStr != "1990-01-01" {
		t.Errorf("expected fallback birth date 1990-01-01, got %s", res.BirthDateStr)
	}
	if res.Eastern.NatalBaZi == nil || len(res.Eastern.NatalBaZi.Pillars) != 3 {
		t.Errorf("expected 3 natal BaZi pillars when TimeUnknown=true")
	}
}
